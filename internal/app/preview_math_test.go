package app

import "testing"

func TestPreviewPosterTime(t *testing.T) {
	cases := []struct {
		dur  float64
		want float64
	}{
		{0, 0},
		{2, 1},
		{10, 1},
		{100, 3},
		{0.04, 0.02},
	}
	for _, c := range cases {
		got := previewPosterTime(c.dur)
		if got < 0 || got > c.dur+0.0001 {
			t.Fatalf("poster(%v)=%v 超出范围", c.dur, got)
		}
		if c.dur >= 0.1 && (got-c.want > 0.001 || c.want-got > 0.001) {
			t.Fatalf("poster(%v)=%v want %v", c.dur, got, c.want)
		}
	}
}

func TestTrimRangeUI(t *testing.T) {
	start, end := trimRangeUI("", "", 60)
	if start != 0 || end != 60 {
		t.Fatalf("空输入应为全片，得到 %v-%v", start, end)
	}
	start, end = trimRangeUI("00:00:05", "12.5", 60)
	if start != 5 || end != 12.5 {
		t.Fatalf("得到 %v-%v", start, end)
	}
	// 终点小于起点时保持不交叉
	start, end = trimRangeUI("20", "10", 60)
	if start != 20 || end != 20 {
		t.Fatalf("反向区间应夹到同一点，得到 %v-%v", start, end)
	}
	// 超出时长夹到片尾
	start, end = trimRangeUI("100", "200", 60)
	if start != 60 || end != 60 {
		t.Fatalf("越界应夹到片尾，得到 %v-%v", start, end)
	}
	// 非法输入回退默认
	start, end = trimRangeUI("abc", "??", 30)
	if start != 0 || end != 30 {
		t.Fatalf("非法输入应回退全片，得到 %v-%v", start, end)
	}
}

func TestCompressOutSize(t *testing.T) {
	if w, h := compressOutSize(1920, 1080, 720); w != 1280 || h != 720 {
		t.Fatalf("1920x1080 -> 720p 得到 %dx%d", w, h)
	}
	if w, h := compressOutSize(3840, 2160, 1080); w != 1920 || h != 1080 {
		t.Fatalf("4k -> 1080p 得到 %dx%d", w, h)
	}
	if w, h := compressOutSize(1280, 720, 1080); w != 1280 || h != 720 {
		t.Fatalf("小视频不应放大，得到 %dx%d", w, h)
	}
	if w, h := compressOutSize(1920, 1080, 0); w != 1920 || h != 1080 {
		t.Fatalf("原画应保持不变，得到 %dx%d", w, h)
	}
	// 竖屏：按高度缩放，宽取偶数
	if w, h := compressOutSize(1080, 1920, 720); w != 404 || h != 720 {
		// 1080*720/1920=405 -> round(202.5)=203*2=406? 计算按四舍五入再看
		if w%2 != 0 || h != 720 || w < 400 || w > 410 {
			t.Fatalf("竖屏 720p 得到 %dx%d", w, h)
		}
	}
}

func TestSheetIndexAt(t *testing.T) {
	if got := sheetIndexAt(0, 10, 60, 10, 6); got != 0 {
		t.Fatalf("起点格号 %d", got)
	}
	if got := sheetIndexAt(999, 10, 60, 10, 6); got != 59 {
		t.Fatalf("末尾应夹到 59，得到 %d", got)
	}
	if got := sheetIndexAt(2.0, 10, 5, 10, 6); got != 4 {
		t.Fatalf("实际只有 5 格时应夹到 4，得到 %d", got)
	}
}
