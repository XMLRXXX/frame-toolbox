package app

import (
	"math"
	"testing"
)

func relLum(c uint32) float64 {
	f := func(v uint32) float64 {
		s := float64(v) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*f(c&0xFF) + 0.7152*f((c>>8)&0xFF) + 0.0722*f((c>>16)&0xFF)
}

func contrast(a, b uint32) float64 {
	l1, l2 := relLum(a), relLum(b)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func TestThemeModeParseAndCycle(t *testing.T) {
	if parseThemeMode("light") != modeLight || parseThemeMode(" DARK ") != modeDark || parseThemeMode("\ufeffdark") != modeDark || parseThemeMode("x") != modeSystem {
		t.Fatal("parseThemeMode")
	}
	if cycleThemeMode(modeSystem) != modeLight || cycleThemeMode(modeLight) != modeDark || cycleThemeMode(modeDark) != modeSystem {
		t.Fatal("cycleThemeMode")
	}
	if themeIsDark(modeSystem, true) || !themeIsDark(modeSystem, false) {
		t.Fatal("resolve theme")
	}
	if resolveTheme(modeLight, false) != lightPalette || resolveTheme(modeDark, true) != darkPalette {
		t.Fatal("explicit theme override")
	}
}

func TestThemeContrast(t *testing.T) {
	for name, p := range map[string]palette{"light": lightPalette, "dark": darkPalette} {
		if c := contrast(p.TEXT, p.BG); c < 7 {
			t.Errorf("%s text/bg %.2f", name, c)
		}
		if c := contrast(p.TEXT, p.SURFACE); c < 7 {
			t.Errorf("%s text/surface %.2f", name, c)
		}
		if c := contrast(p.MUTED, p.SURFACE); c < 4.5 {
			t.Errorf("%s muted/surface %.2f", name, c)
		}
		if c := contrast(p.ON_ACCENT, p.ACCENT_FILL); c < 4.5 {
			t.Errorf("%s onAccent/fill %.2f", name, c)
		}
		if c := contrast(p.ON_ACCENT, p.ACCENT); c < 3 {
			t.Errorf("%s onAccent/accent %.2f", name, c)
		}
	}
}
