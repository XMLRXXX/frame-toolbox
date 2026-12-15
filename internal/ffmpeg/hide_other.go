//go:build !windows

package ffmpeg

import "os/exec"

// HideWin 在非 Windows 平台没有黑框问题，保留同一签名方便交叉单测。
var HideWin func(*exec.Cmd)

func HideWindow(cmd *exec.Cmd) {}
// Ensure 非 Windows 平台只在测试时用：优先 ExeOverride，否则找系统 ffmpeg。
func Ensure() (string, error) {
	if ExeOverride != "" {
		return ExeOverride, nil
	}
	return exec.LookPath("ffmpeg")
}

func Ready() bool { return true }
