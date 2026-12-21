package app

import "strings"

// 主题模式：默认跟随 Windows 深浅色。
type themeMode int

const (
	modeSystem themeMode = iota
	modeLight
	modeDark
)

var currentThemeMode = modeSystem

var (
	colBg         uint32
	colSurface    uint32
	colSurface2   uint32
	colLine       uint32
	colText       uint32
	colMuted      uint32
	colMuted2     uint32
	colAccent     uint32
	colAccent2    uint32
	colAccentFill uint32
	colAccentHov  uint32
	colInk        uint32
	colOnAccent   uint32
	colDanger     uint32
	colGreen      uint32
	colRangeIn    uint32
	colRangeOut   uint32
	colWarn       uint32
	colCard       uint32
	colBtnBg      uint32
	colHover      uint32
	colActive     uint32
	colInput      uint32
	colSegSel     uint32
	colSegTxt     uint32
	colToastBg    uint32
	colToastText  uint32
	colHint       uint32
	colKbdBg      uint32

	colBlack = uint32(0x00000000)
	colWhite = uint32(0x00ffffff)
)

type palette struct {
	BG, SURFACE, SURFACE2, LINE, TEXT, MUTED, MUTED2, HINT uint32
	ACCENT, ACCENT2, ACCENT_FILL, ACCENT_HOV               uint32
	ON_ACCENT, DANGER, GREEN, RANGE_IN, RANGE_OUT, WARN    uint32
	CARD, BTN, HOVER, ACTIVE, INPUT, SEGSEL, SEGTXT        uint32
	TOAST_BG, TOAST_TEXT, KBD                              uint32
}

func hex(v uint32) uint32 { return ((v & 0xFF) << 16) | (v & 0xFF00) | ((v >> 16) & 0xFF) }

var lightPalette = palette{
	BG: hex(0xF5F5F7), SURFACE: hex(0xFFFFFF), SURFACE2: hex(0xFAFAFC), LINE: hex(0xE5E5EA),
	TEXT: hex(0x1D1D1F), MUTED: hex(0x6E6E73), MUTED2: hex(0x3A3A3C), HINT: hex(0x8E8E93),
	ACCENT: hex(0x0A84FF), ACCENT2: hex(0x0071E3), ACCENT_FILL: hex(0x0066CC), ACCENT_HOV: hex(0x0057B0),
	ON_ACCENT: hex(0xFFFFFF), DANGER: hex(0xD70015), GREEN: hex(0x248A3D),
	RANGE_IN: hex(0x248A3D), RANGE_OUT: hex(0xC93400), WARN: hex(0xFF9500),
	CARD: hex(0xFAFAFC), BTN: hex(0xF2F2F7), HOVER: hex(0xF0F1F4), ACTIVE: hex(0xE8E9ED),
	INPUT: hex(0xFFFFFF), SEGSEL: hex(0x0A84FF), SEGTXT: hex(0xFFFFFF),
	TOAST_BG: hex(0x1D1D1F), TOAST_TEXT: hex(0xF5F5F7), KBD: hex(0xF2F2F7),
}

var darkPalette = palette{
	BG: hex(0x0D0D10), SURFACE: hex(0x18181C), SURFACE2: hex(0x202024), LINE: hex(0x2C2C30),
	TEXT: hex(0xF5F5F7), MUTED: hex(0xA1A1A6), MUTED2: hex(0xD1D1D6), HINT: hex(0x6E6E73),
	ACCENT: hex(0x409CFF), ACCENT2: hex(0x0A84FF), ACCENT_FILL: hex(0x409CFF), ACCENT_HOV: hex(0x5BA8FF),
	ON_ACCENT: hex(0x06121F), DANGER: hex(0xFF453A), GREEN: hex(0x30D158),
	RANGE_IN: hex(0x30D158), RANGE_OUT: hex(0xFF9F0A), WARN: hex(0xFF9F0A),
	CARD: hex(0x202024), BTN: hex(0x242428), HOVER: hex(0x2A2A2E), ACTIVE: hex(0x2C2C30),
	INPUT: hex(0x202024), SEGSEL: hex(0x409CFF), SEGTXT: hex(0x06121F),
	TOAST_BG: hex(0xF5F5F7), TOAST_TEXT: hex(0x1D1D1F), KBD: hex(0x242428),
}

func applyPalette(p palette) {
	colBg, colSurface, colSurface2, colLine = p.BG, p.SURFACE, p.SURFACE2, p.LINE
	colText, colMuted, colMuted2, colHint = p.TEXT, p.MUTED, p.MUTED2, p.HINT
	colAccent, colAccent2, colAccentFill, colAccentHov = p.ACCENT, p.ACCENT2, p.ACCENT_FILL, p.ACCENT_HOV
	colInk, colOnAccent = p.ON_ACCENT, p.ON_ACCENT
	colDanger, colGreen, colRangeIn, colRangeOut, colWarn = p.DANGER, p.GREEN, p.RANGE_IN, p.RANGE_OUT, p.WARN
	colCard, colBtnBg, colHover, colActive = p.CARD, p.BTN, p.HOVER, p.ACTIVE
	colInput, colSegSel, colSegTxt = p.INPUT, p.SEGSEL, p.SEGTXT
	colToastBg, colToastText, colKbdBg = p.TOAST_BG, p.TOAST_TEXT, p.KBD
}

func parseThemeMode(s string) themeMode {
	s = strings.TrimPrefix(strings.TrimSpace(s), "\ufeff")
	switch strings.ToLower(s) {
	case "light":
		return modeLight
	case "dark":
		return modeDark
	default:
		return modeSystem
	}
}

func themeLabel(m themeMode) string {
	switch m {
	case modeLight:
		return "外观：浅色"
	case modeDark:
		return "外观：深色"
	default:
		return "外观：跟随"
	}
}

func resolveTheme(mode themeMode, sysLight bool) palette {
	switch mode {
	case modeLight:
		return lightPalette
	case modeDark:
		return darkPalette
	default:
		if sysLight {
			return lightPalette
		}
		return darkPalette
	}
}

func themeIsDark(mode themeMode, sysLight bool) bool {
	return resolveTheme(mode, sysLight).BG == darkPalette.BG
}

func cycleThemeMode(m themeMode) themeMode {
	switch m {
	case modeSystem:
		return modeLight
	case modeLight:
		return modeDark
	default:
		return modeSystem
	}
}

func applyTheme(mode themeMode, sysLight bool) {
	currentThemeMode = mode
	applyPalette(resolveTheme(mode, sysLight))
}

func init() { applyPalette(darkPalette) }

// 设计尺寸（96dpi 逻辑像素）
const (
	designW = 1440
	designH = 940

	padX      = 22 // 页面左右留白
	panelW    = 344
	gapMain   = 18
	cardRad   = 16
	btnRad    = 10
	smallRad  = 8
	inputH    = 36
	rowH      = 40
	chipH     = 28
	appbarH   = 56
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
