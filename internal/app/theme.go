//go:build windows

package app

// 配色与尺寸，照搬网页版（web/index.html 的 :root）
const (
	colBg       = 0x00100a07 // #070a10
	colSurface  = 0x001f150f // #0f151f
	colSurface2 = 0x00261a12 // #121a26
	colLine     = 0x0036271d // #1d2736
	colText     = 0x00f8eee7 // #e7eef8
	colMuted    = 0x00a28c7d // #7d8ca2
	colAccent   = 0x00eed322 // #22d3ee
	colAccent2  = 0x00b7a50e // #0ea5b7
	colInk      = 0x002a2204 // #04222a
	colDanger   = 0x007171f8 // #f87171
	colGreen    = 0x0055c522 // #22c55e
	colRangeIn  = 0x0055c522 // #22c55e 区间起点（绿）
	colRangeOut = 0x000b9ef5 // #f59e0b 区间终点（琥珀）
	colCard     = 0x00190c12 // #0c1219 结果卡底色
	colBtnBg    = 0x00261b13 // #131b26 按钮底色
	colBlack    = 0x00000000
	colWhite    = 0x00ffffff
	colHint     = 0x00856f5f // #5f6f85
	colKbdBg    = 0x002f2218 // #18222f

	// 设计尺寸（96dpi 逻辑像素）
	designW = 1440
	designH = 940

	padX      = 22 // 页面左右留白
	panelW    = 344
	gapMain   = 18
	cardRad   = 18
	btnRad    = 11
	smallRad  = 9
	inputH    = 38
	rowH      = 40
	chipH     = 28
	appbarH   = 30
	timelineH = 44
	ctrlH     = 160
	cardTopH  = 44  // 视频卡顶条
	twoColMin = 820 // 左栏至少这么宽才拆双栏
)

func lerpColor(a, b uint32, t float64) uint32 {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	ar, ag, ab := float64(a&0xFF), float64((a>>8)&0xFF), float64((a>>16)&0xFF)
	br, bg, bb := float64(b&0xFF), float64((b>>8)&0xFF), float64((b>>16)&0xFF)
	return uint32(ar+(br-ar)*t) | uint32(ag+(bg-ag)*t)<<8 | uint32(ab+(bb-ab)*t)<<16
}
// mix 按比例混合两个颜色，t 是 b 的占比
func mix(a, b uint32, t float64) uint32 {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	ar, ag, ab := float64(a&0xFF), float64((a>>8)&0xFF), float64((a>>16)&0xFF)
	br, bg, bb := float64(b&0xFF), float64((b>>8)&0xFF), float64((b>>16)&0xFF)
	return uint32(ar+(br-ar)*t) | uint32(ag+(bg-ag)*t)<<8 | uint32(ab+(bb-ab)*t)<<16
}
