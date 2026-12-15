package ffmpeg

import (
	"bufio"
	"context"
	"errors"
	"os/exec"
	"strconv"
	"strings"
)

// ExeOverride 仅测试用：为空时走内置 ffmpeg（Ensure 释放出来的 exe）。
var ExeOverride string

func runExe() (string, error) {
	if ExeOverride != "" {
		return ExeOverride, nil
	}
	return Ensure()
}

// tailBuf 只保留 stderr 末尾一段，出错时用来取原因
type tailBuf struct {
	b   []byte
	max int
}

func (t *tailBuf) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > t.max {
		t.b = t.b[len(t.b)-t.max:]
	}
	return len(p), nil
}

// Run 执行一次 ffmpeg 转码/封装任务。
// args 里要带输入和输出；totalDur>0 时按 out_time_us 报进度（0..99，结束报 100）。
// 返回 stderr 末尾文本；ctx 取消时返回 ctx.Err()。
func Run(ctx context.Context, args []string, totalDur float64, onPct func(int)) (string, error) {
	exe, err := runExe()
	if err != nil {
		return "", err
	}
	full := make([]string, 0, len(args)+6)
	full = append(full, "-hide_banner", "-nostdin", "-y", "-progress", "pipe:1", "-nostats")
	full = append(full, args...)
	cmd := exec.CommandContext(ctx, exe, full...)
	if HideWin != nil {
		HideWin(cmd)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	tb := &tailBuf{max: 8192}
	cmd.Stderr = tb
	if err := cmd.Start(); err != nil {
		return "", err
	}
	last := -1
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch k {
		case "out_time_us", "out_time_ms":
			if totalDur <= 0 || onPct == nil {
				continue
			}
			us, perr := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if perr != nil || us < 0 {
				continue
			}
			pct := int(float64(us) / (totalDur * 1e6) * 100)
			if pct < 0 {
				pct = 0
			}
			if pct > 99 {
				pct = 99
			}
			if pct != last {
				last = pct
				onPct(pct)
			}
		case "progress":
			if strings.TrimSpace(v) == "end" && onPct != nil {
				onPct(100)
			}
		}
	}
	werr := cmd.Wait()
	out := string(tb.b)
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	if werr != nil {
		msg := FailReason(out)
		if msg == "" {
			msg = werr.Error()
		}
		return out, errors.New(msg)
	}
	return out, nil
}

// FailReason 从 stderr 末尾挑出最像原因的一行
func FailReason(stderr string) string {
	lines := strings.Split(stderr, "\n")
	pick := ""
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		low := strings.ToLower(ln)
		if strings.Contains(low, "error") || strings.Contains(low, "invalid") ||
			strings.Contains(low, "no such") || strings.Contains(low, "not found") ||
			strings.Contains(low, "unable") || strings.Contains(low, "unknown") ||
			strings.Contains(low, "matches no streams") || strings.Contains(low, "permission") ||
			strings.Contains(low, "already exists") || strings.Contains(low, "does not contain") {
			pick = ln
		}
	}
	if pick == "" {
		for i := len(lines) - 1; i >= 0; i-- {
			if s := strings.TrimSpace(lines[i]); s != "" {
				pick = s
				break
			}
		}
	}
	if strings.HasPrefix(pick, "Error ") || strings.HasPrefix(pick, "error ") {
		// 已经够短的就保留
	}
	r := []rune(pick)
	if len(r) > 160 {
		pick = string(r[:160]) + "…"
	}
	return pick
}

// Itoa 小工具
func itoa(v int) string { return strconv.Itoa(v) }

