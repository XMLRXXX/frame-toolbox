package app

import (
	"fmt"
	"math"

	"tinytools/frame-toolbox/internal/ffmpeg"
)

/* ---------------- 工具页预览用到的纯计算 ---------------- */

// previewPosterTime 首次打开视频时取哪一帧当封面。
// 短片取中间，长片取前 10% 且不超过 3 秒，尽量避开片头黑场。
func previewPosterTime(dur float64) float64 {
	if dur <= 0 {
		return 0
	}
	if dur <= 3 {
		return dur * 0.5
	}
	t := dur * 0.1
	if t > 3 {
		t = 3
	}
	if t > dur-0.05 {
		t = dur - 0.05
	}
	if t < 0 {
		t = 0
	}
	return t
}

// previewClampTime 把预览时间夹在 [0, 时长-0.02] 内，避免 seek 到片尾取不出帧。
func previewClampTime(t, dur float64) float64 {
	if dur <= 0 {
		return 0
	}
	if t < 0 {
		t = 0
	}
	max := dur - 0.02
	if max < 0 {
		max = 0
	}
	if t > max {
		t = max
	}
	return t
}

// frameCacheKey 帧缓存键：毫秒取整，拖到同一位置时不重复取帧。
func frameCacheKey(t float64) int64 {
	if t < 0 {
		t = 0
	}
	return int64(math.Round(t * 1000))
}

// trimRangeUI 把起点/终点输入框文字换算成预览用的区间。
// 空值按开头/结尾，非法值也回退到默认；终点不会小于起点，方便界面绘制。
func trimRangeUI(ta, tb string, dur float64) (float64, float64) {
	if dur <= 0 {
		return 0, 0
	}
	start, end := 0.0, dur
	if v, ok := ffmpeg.ParseClock(ta); ok {
		start = clampDur(v, dur)
	}
	if v, ok := ffmpeg.ParseClock(tb); ok {
		end = clampDur(v, dur)
	}
	if end < start {
		end = start
	}
	return start, end
}

func clampDur(v, dur float64) float64 {
	if v < 0 {
		return 0
	}
	if v > dur {
		return dur
	}
	return v
}

// compressOutSize 按预览的分辨率档位算出输出尺寸，只缩不放，宽取偶数。
func compressOutSize(w, h, res int) (int, int) {
	if w <= 0 || h <= 0 || res <= 0 || h <= res {
		return w, h
	}
	nw := int(math.Round(float64(w)*float64(res)/float64(h)/2)) * 2
	if nw < 2 {
		nw = 2
	}
	return nw, res
}

// sheetIndexAt 时间 → 缩略图拼图格号（10x6 拼图，总共 60 格）。
func sheetIndexAt(t, fps float64, n int32, cols, rows int) int32 {
	if n <= 0 {
		n = int32(cols * rows)
	}
	last := n - 1
	max := int32(cols*rows - 1)
	if last > max {
		last = max
	}
	if last < 0 {
		return 0
	}
	if fps <= 0 {
		return 0
	}
	i := int32(t*fps + 0.5)
	if i < 0 {
		i = 0
	}
	if i > last {
		i = last
	}
	return i
}

// pmDurShort 预览里的短时间显示：不到 1 小时用 m:ss.s，超过用 h:mm:ss。
func pmDurShort(t float64) string {
	if t < 0 {
		t = 0
	}
	if t >= 3600 {
		h := int(t) / 3600
		m := (int(t) % 3600) / 60
		s := int(t) % 60
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	m := int(t) / 60
	s := t - float64(m*60)
	return fmt.Sprintf("%d:%04.1f", m, s)
}

// pmSizeShort 文件大小简写，供媒体信息条使用。
func pmSizeShort(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.2f GB", float64(n)/float64(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/float64(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(n)/1024)
	}
	return fmt.Sprintf("%d B", n)
}
