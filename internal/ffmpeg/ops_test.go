package ffmpeg

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func needFF(t *testing.T) string {
	exe, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("no ffmpeg")
	}
	ExeOverride = exe
	return exe
}

func gen(t *testing.T, args ...string) {
	t.Helper()
	cmd := exec.Command("ffmpeg", append([]string{"-hide_banner", "-nostdin", "-y"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("gen %v: %v\n%s", args, err, out)
	}
}

func TestParseClock(t *testing.T) {
	cases := []struct {
		in   string
		want float64
		ok   bool
	}{
		{"12.5", 12.5, true},
		{"1:02", 62, true},
		{"1:02:03.5", 3723.5, true},
		{"00:00:05.250", 5.25, true},
		{"", 0, false},
		{"abc", 0, false},
		{"1:2:3:4", 0, false},
		{"-3", 0, false},
	}
	for _, c := range cases {
		got, ok := ParseClock(c.in)
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("ParseClock(%q)=%v,%v want %v,%v", c.in, got, ok, c.want, c.ok)
		}
	}
	if FmtClock(3723.5) != "01:02:03.500" {
		t.Errorf("FmtClock=%s", FmtClock(3723.5))
	}
}

func TestOpsEndToEnd(t *testing.T) {
	needFF(t)
	dir := t.TempDir()
	v1 := filepath.Join(dir, "a.mp4")
	v2 := filepath.Join(dir, "b.mp4")
	gen(t, "-f", "lavfi", "-i", "testsrc=size=640x360:rate=25:duration=3", "-f", "lavfi", "-i", "sine=frequency=440:duration=3", "-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest", v1)
	gen(t, "-f", "lavfi", "-i", "testsrc=size=320x240:rate=30:duration=2", "-c:v", "libx264", "-pix_fmt", "yuv420p", v2) // 无音轨，参数也不同
	ctx := context.Background()

	run := func(name string, args []string, dur float64) string {
		out := filepath.Join(dir, name)
		if n := len(args); n > 0 && args[n-1] == "" {
			args[n-1] = out
		} else {
			args = append(append([]string{}, args...), out)
		}
		st, err := Run(ctx, args, dur, nil)
		if err != nil {
			t.Fatalf("%s failed: %v\n%s", name, err, st)
		}
		if fi, err := os.Stat(out); err != nil || fi.Size() == 0 {
			t.Fatalf("%s not produced", name)
		}
		return out
	}

	// 进度回调
	lastPct := -1
	cmdArgs := CompressArgs(v1, filepath.Join(dir, "c.mp4"), 28, 240)
	if _, err := Run(ctx, cmdArgs, 3, func(p int) { lastPct = p }); err != nil {
		t.Fatalf("compress: %v", err)
	}
	if lastPct != 100 {
		t.Errorf("progress last=%d", lastPct)
	}

	run("cut_copy.mp4", TrimArgs(v1, "", 1, 2, false), 1)
	run("cut_re.mp4", TrimArgs(v1, "", 1, 2, true), 1)
	run("conv.mkv", ConvertVideoArgs(v1, "", "mkv"), 3)
	run("conv.ts", ConvertVideoArgs(v1, "", "ts"), 3)
	run("conv.mov", ConvertVideoArgs(v1, "", "mov"), 3)
	// WebM 依赖系统 ffmpeg 编解码器，缺就跳过
	if out, err := exec.Command("ffmpeg", "-hide_banner", "-encoders").Output(); err == nil && strings.Contains(string(out), "libvpx-vp9") {
		run("conv.webm", ConvertVideoArgs(v1, "", "webm"), 3)
	}
	// 合并（无损）
	list := filepath.Join(dir, "list.txt")
	_ = os.WriteFile(list, []byte(ConcatList([]string{v1, v1})), 0o644)
	run("merge_copy.mp4", ConcatCopyArgs(list, ""), 6)
	// 合并（回退：先归一化）
	n1 := run("n1.mp4", NormalizeSegArgs(v1, "", 640, 360, 30, true, 3), 3)
	n2 := run("n2.mp4", NormalizeSegArgs(v2, "", 640, 360, 30, false, 2), 2)
	_ = os.WriteFile(list, []byte(ConcatList([]string{n1, n2})), 0o644)
	run("merge_re.mp4", ConcatCopyArgs(list, ""), 5)

	// 音频
	run("ex_copy.m4a", AudioExtractArgs(v1, "", "copy"), 3)
	run("ex_mp3.mp3", AudioExtractArgs(v1, "", "mp3"), 3)
	run("ex_flac.flac", AudioExtractArgs(v1, "", "flac"), 3)
	run("ex_wav.wav", AudioExtractArgs(v1, "", "wav"), 3)
	mp3 := run("to.mp3", ToMP3Args(v1, "", 128), 3)
	run("aconv.m4a", AConvertArgs(mp3, "", "m4a", 128), 3)
	run("aconv.ogg", AConvertArgs(mp3, "", "ogg", 128), 3)
	run("amerge.mp3", AudioConcatArgs([]string{v1, v1}, "", "mp3", 128), 6)

	// 图片
	webp := run("x.webp", WebPArgs(v1, "", 80), 0)
	if st, err := os.Stat(webp); err != nil || st.Size() == 0 {
		t.Fatalf("webp empty")
	}
}

func TestFailReason(t *testing.T) {
	s := "[in#0] Error opening input: No such file or directory\nConversion failed!"
	if r := FailReason(s); !strings.Contains(r, "Error") {
		t.Errorf("got %q", r)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	needFF(t)
	_, err := Run(ctx, []string{"-f", "lavfi", "-i", "testsrc=duration=30:size=1280x720:rate=30", "-f", "null", "-"}, 30, nil)
	if err == nil {
		t.Errorf("expected timeout cancel")
	}
}