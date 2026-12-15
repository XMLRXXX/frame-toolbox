//go:build windows

package ffmpeg

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// 内置 ffmpeg 静态版，用来解浏览器不认识的封装和编码（MKV / AVI / HEVC / ProRes …）。
// 仓库里 bin 目录只有占位说明，正式构建前用 tools/fetch-ffmpeg.* 把 exe 放进去。
//
//go:embed bin
var binFS embed.FS

const ffmpegBuild = "7.1"

// 由 app 包注入，避免循环依赖
var (
	DataDir func() string
	HideWin func(*exec.Cmd)
)

var (
	ffOnce sync.Once
	ffPath string
	ffErr  error
	ffSem  = make(chan struct{}, 3)
)

func Ensure() (string, error) {
	ffOnce.Do(func() {
		data, err := binFS.ReadFile("bin/ffmpeg.exe")
		if err != nil || len(data) < 1<<20 {
			ffErr = errors.New("安装包不完整：没有内置 ffmpeg，请重新下载完整版")
			return
		}
		d := ""
		if DataDir != nil {
			d = DataDir()
		}
		if d == "" {
			ffErr = errors.New("找不到可写的缓存目录")
			return
		}
		dst := filepath.Join(d, "ffmpeg-"+ffmpegBuild+".exe")
		if st, err := os.Stat(dst); err == nil && st.Size() == int64(len(data)) {
			ffPath = dst
			return
		}
		tmp := dst + ".tmp"
		if err := os.WriteFile(tmp, data, 0o755); err != nil {
			ffErr = fmt.Errorf("释放解码器失败（可能被杀软拦了）：%w", err)
			return
		}
		_ = os.Remove(dst)
		if err := os.Rename(tmp, dst); err != nil {
			ffErr = fmt.Errorf("释放解码器失败：%w", err)
			return
		}
		ffPath = dst
	})
	return ffPath, ffErr
}

func Ready() bool {
	b, err := binFS.ReadFile("bin/ffmpeg.exe")
	return err == nil && len(b) > 1<<20
}

type Info struct {
	OK       bool
	Err      string
	Width    int
	Height   int
	Duration float64
	FPS      float64
	Codec    string
	Rotate   int
	Start    float64 // 容器起始时间，mp4 常见 0，部分封装非 0，抽帧时间要扣掉

	// 媒体信息面板用，全部从同一次 -i 的 stderr 里解析，不多跑进程
	Container string
	Profile   string
	PixFmt    string
	VBitrate  int
	ACodec    string
	ASample   int
	AChannels string
	ABitrate  int
	Size      int64 // 文件字节数
	HasVideo  bool
	HasAudio  bool
}

var (
	reDur    = regexp.MustCompile(`Duration:\s*(\d+):(\d+):(\d+(?:\.\d+)?)`)
	reVideo  = regexp.MustCompile(`Stream #\d+:\d+.*?: Video:\s*([A-Za-z0-9_]+)`)
	reSize   = regexp.MustCompile(`,\s*(\d{2,5})x(\d{2,5})[,\s\[]`)
	reFPS    = regexp.MustCompile(`([\d.]+)\s*fps`)
	reRotate = regexp.MustCompile(`rotate\s*:\s*(-?\d+)`)
	reStart  = regexp.MustCompile(`start:\s*(-?\d+(?:\.\d+)?)`)
	reCont   = regexp.MustCompile(`Input #0,\s*([^,]+),`)
	reProf   = regexp.MustCompile(`Video:\s*[A-Za-z0-9_]+\s*\(([^)]*)\)`)
	rePix    = regexp.MustCompile(`\),\s*(yuv[0-9a-z]+|rgb[0-9a-z]+|gbr[0-9a-z]+|gray[0-9]*|nv1[12]|p0[0-9]+[a-z]*),`)
	reVbr    = regexp.MustCompile(`Video:[^\n]*?(\d+)\s*kb/s`)
	reACodec = regexp.MustCompile(`Audio:\s*([A-Za-z0-9_]+)`)
	reASamp  = regexp.MustCompile(`(\d+)\s*Hz`)
	reAChan  = regexp.MustCompile(`(mono|stereo|quad|5\.1|7\.1)`)
	reAbr    = regexp.MustCompile(`Audio:[^\n]*?(\d+)\s*kb/s`)
	rePts    = regexp.MustCompile(`pts_time:\s*(-?\d+(?:\.\d+)?)`)
)

// Probe 读视频信息（要求有画面，抽帧页用）。
func Probe(path string) Info { return probe(path, true) }

// ProbeMedia 读媒体信息（纯音频文件也返回 OK，工具箱用）。
func ProbeMedia(path string) Info { return probe(path, false) }

func probe(path string, requireVideo bool) Info {
	exe, err := Ensure()
	if err != nil {
		return Info{Err: err.Error()}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-hide_banner", "-nostdin", "-i", path)
	if HideWin != nil {
		HideWin(cmd)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	_ = cmd.Run() // 不带输出参数时必然非 0，正常

	out := stderr.String()
	info := Info{}
	if m := reDur.FindStringSubmatch(out); m != nil {
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi(m[2])
		sec, _ := strconv.ParseFloat(m[3], 64)
		info.Duration = float64(h*3600+mi*60) + sec
	}
	if m := reVideo.FindStringSubmatch(out); m != nil {
		info.Codec = strings.ToLower(m[1])
		info.HasVideo = true
	}
	if m := reSize.FindStringSubmatch(out); m != nil {
		info.Width, _ = strconv.Atoi(m[1])
		info.Height, _ = strconv.Atoi(m[2])
	}
	if m := reFPS.FindStringSubmatch(out); m != nil {
		info.FPS, _ = strconv.ParseFloat(m[1], 64)
	}
	if m := reRotate.FindStringSubmatch(out); m != nil {
		r, _ := strconv.Atoi(m[1])
		info.Rotate = r
		if r%180 != 0 && info.Width > 0 {
			info.Width, info.Height = info.Height, info.Width
		}
	}
	if m := reACodec.FindStringSubmatch(out); m != nil {
		info.ACodec = strings.ToLower(m[1])
		info.HasAudio = true
		if m2 := reASamp.FindStringSubmatch(out); m2 != nil {
			info.ASample, _ = strconv.Atoi(m2[1])
		}
		if m2 := reAChan.FindStringSubmatch(out); m2 != nil {
			info.AChannels = m2[1]
		}
		if m2 := reAbr.FindStringSubmatch(out); m2 != nil {
			info.ABitrate, _ = strconv.Atoi(m2[1])
		}
	}
	if info.Duration <= 0 || (requireVideo && info.Width <= 0) || (!requireVideo && !info.HasVideo && !info.HasAudio) {
		if requireVideo {
			info.Err = "这个文件 ffmpeg 也读不出画面，可能是纯音频或文件损坏"
		} else {
			info.Err = "ffmpeg 读不出这个文件，可能已损坏或格式不支持"
		}
		return info
	}
	if info.FPS <= 0 {
		info.FPS = 30
	}
	if fi, err := os.Stat(path); err == nil {
		info.Size = fi.Size()
	}
	if m := reCont.FindStringSubmatch(out); m != nil {
		info.Container = strings.TrimSpace(m[1])
		if i := strings.Index(info.Container, ","); i > 0 {
			info.Container = info.Container[:i]
		}
	}
	if m := reProf.FindStringSubmatch(out); m != nil {
		info.Profile = strings.TrimSpace(m[1])
	}
	if m := rePix.FindStringSubmatch(out); m != nil {
		info.PixFmt = m[1]
	}
	if m := reVbr.FindStringSubmatch(out); m != nil {
		info.VBitrate, _ = strconv.Atoi(m[1])
	}
	if m := reStart.FindStringSubmatch(out); m != nil {
		s, _ := strconv.ParseFloat(m[1], 64)
		if s > 0 && s < 60 {
			info.Start = s
		}
	}
	info.OK = true
	return info
}

func encArgs(format string) []string {
	switch format {
	case "png":
		return []string{"-vcodec", "png"}
	case "webp":
		return []string{"-vcodec", "libwebp", "-lossless", "0", "-q:v", "90", "-compression_level", "4"}
	default:
		return []string{"-vcodec", "mjpeg", "-q:v", "3"}
	}
}

// Frame 取某一时刻的一帧，返回编码后的字节
func Frame(path string, t float64, maxW int, format string) ([]byte, error) {
	exe, err := Ensure()
	if err != nil {
		return nil, err
	}
	if maxW <= 0 || maxW > 4096 {
		maxW = 1920
	}
	ffSem <- struct{}{}
	defer func() { <-ffSem }()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	vf := fmt.Sprintf("scale=w='min(%d,iw)':h=-2", maxW)
	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin",
		"-ss", strconv.FormatFloat(t, 'f', 3, 64),
		"-i", path, "-frames:v", "1", "-an", "-sn", "-vf", vf, "-f", "image2pipe"}
	args = append(args, encArgs(format)...)
	args = append(args, "pipe:1")

	cmd := exec.CommandContext(ctx, exe, args...)
	if HideWin != nil {
		HideWin(cmd)
	}
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}
	if out.Len() < 100 {
		return nil, errors.New("这一帧取不出来，可能超出了视频时长")
	}
	return out.Bytes(), nil
}

// Plan 是一次批量取帧的计划
type Plan struct {
	Mode   string
	Value  float64
	Times  string
	Dur    float64
	FPS    float64
	Points []float64
}

// BuildPlan 复刻网页版的四种模式，算出所有时间点（秒）
func BuildPlan(mode string, value float64, times string, dur, fps float64) []float64 {
	if dur <= 0 {
		return nil
	}
	if fps <= 0 {
		fps = 30
	}
	var pts []float64
	switch mode {
	case "sec":
		if value <= 0 {
			value = 1
		}
		for t := 0.0; t < dur; t += value {
			pts = append(pts, t)
		}
	case "frame":
		if value < 1 {
			value = 1
		}
		gap := int(value)
		total := int(dur * fps)
		for i := 0; i < total; i += gap {
			pts = append(pts, float64(i)/fps)
		}
	case "uniform":
		n := int(value)
		if n < 1 {
			n = 1
		}
		if n > 500 {
			n = 500
		}
		for i := 0; i < n; i++ {
			pts = append(pts, dur*float64(i)/float64(n))
		}
	case "time":
		for _, part := range strings.Split(times, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			if v, err := strconv.ParseFloat(part, 64); err == nil && v >= 0 && v < dur {
				pts = append(pts, v)
			}
		}
	}
	// 去重 + 排序
	sort.Float64s(pts)
	out := pts[:0]
	last := -1.0
	for _, p := range pts {
		if p-last > 0.0005 {
			out = append(out, p)
			last = p
		}
	}
	return out
}

// Estimate 给界面上「将添加 N 帧」用
func Estimate(plan []float64, dur float64, fps float64) int { return len(plan) }

// ExtractBatch 一次 ffmpeg 调用抽整批帧到 outDir，返回按时间排序的文件路径
// 这是比逐帧调用快得多的关键
func ExtractBatch(path string, pts []float64, maxW int, format string, fps float64, outDir string) ([]string, error) {
	exe, err := Ensure()
	if err != nil {
		return nil, err
	}
	if len(pts) == 0 {
		return nil, nil
	}
	if maxW <= 0 || maxW > 4096 {
		maxW = 1920
	}
	if fps <= 0 {
		fps = 30
	}
	_ = os.MkdirAll(outDir, 0o755)
	ext := format
	if ext == "jpg" {
		ext = "jpg"
	}
	vf := fmt.Sprintf("scale=w='min(%d,iw)':h=-2", maxW)

	ffSem <- struct{}{}
	defer func() { <-ffSem }()

	// 均匀间隔才适合 fps 滤镜；其余情况用 select 表达式按帧号挑
	dur := 0.0
	if len(pts) > 1 {
		// 用每两个点的间隔近似
		gaps := map[float64]int{}
		for i := 1; i < len(pts) && i < 12; i++ {
			g := pts[i] - pts[i-1]
			gaps[float64(int(g*1000))]++
		}
		best, n := 0.0, 0
		for k, c := range gaps {
			if c > n {
				best, n = k, c
			}
		}
		dur = best / 1000
	}

	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin", "-i", path, "-an", "-sn"}
	if dur >= 0.02 && len(pts) > 2 {
		// fps=1/iv 一次抽满
		args = append(args, "-vf", fmt.Sprintf("fps=1/%.4f,%s", dur, vf))
	} else {
		// 指定时间点：逐个 -ss 用 select 模拟不了，退回最多 60 个的逐帧
		args = append(args, "-vf", vf)
	}
	args = append(args, "-q:v", "3")
	out := filepath.Join(outDir, fmt.Sprintf("f_%05d."+ext))
	args = append(args, out)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	if HideWin != nil {
		HideWin(cmd)
	}
	var errb bytes.Buffer
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return nil, errors.New(strings.TrimSpace(errb.String()))
	}
	files, _ := filepath.Glob(filepath.Join(outDir, "f_*."+ext))
	sort.Strings(files)
	return files, nil
}

// HideWindow 给 exec 用：不弹黑框
func HideWindow(cmd *exec.Cmd) {
	if cmd == nil {
		return
	}
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= 0x08000000 // CREATE_NO_WINDOW
}
// Keyframes 扫出所有 I 帧的时间点（秒，已扣掉容器 start_time）。
// -skip_frame nokey 让解码器直接丢掉非关键帧，比全片解码快一个量级。
func Keyframes(path string, start float64) ([]float64, error) {
	exe, err := Ensure()
	if err != nil {
		return nil, err
	}
	ffSem <- struct{}{}
	defer func() { <-ffSem }()

	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()

	// -skip_frame 必须写在 -i 前面才对输入解码器生效
	args := []string{"-hide_banner", "-nostdin", "-skip_frame", "nokey",
		"-i", path, "-an", "-sn", "-vf", "showinfo", "-f", "null", "-"}
	cmd := exec.CommandContext(ctx, exe, args...)
	if HideWin != nil {
		HideWin(cmd)
	}
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(buf.String())
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}

	var ts []float64
	for _, m := range rePts.FindAllStringSubmatch(buf.String(), -1) {
		v, perr := strconv.ParseFloat(m[1], 64)
		if perr != nil {
			continue
		}
		v -= start
		if v < -0.001 {
			continue
		}
		if v < 0 {
			v = 0
		}
		ts = append(ts, v)
	}
	sort.Float64s(ts)
	out := ts[:0]
	last := -1.0
	for _, v := range ts {
		if v-last > 0.0005 {
			out = append(out, v)
			last = v
		}
	}
	if len(out) == 0 {
		return nil, errors.New("这个视频里扫不出关键帧")
	}
	return out, nil
}
