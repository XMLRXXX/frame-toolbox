//go:build windows

package app

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	advapi32      = syscall.NewLazyDLL("advapi32.dll")
	pRegGetValueW = advapi32.NewProc("RegGetValueW")
)

const (
	hkeyCurrentUser   = uintptr(0x80000001)
	rrfRtRegDWORD     = 0x00000010
	wmSettingChange   = 0x001A
	wmDwmColorChanged = 0x0320
)

func systemPrefersLight() bool {
	var v uint32
	sub, _ := syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`)
	val, _ := syscall.UTF16PtrFromString(`AppsUseLightTheme`)
	r, _, _ := pRegGetValueW.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(sub)), uintptr(unsafe.Pointer(val)), rrfRtRegDWORD, 0, uintptr(unsafe.Pointer(&v)), 0)
	if r != 0 {
		return false
	}
	return v != 0
}

func setDarkTitleBar(hwnd uintptr, dark bool) {
	if hwnd == 0 || pDwmSetAttr.Find() != nil {
		return
	}
	v := uint32(0)
	if dark {
		v = 1
	}
	pDwmSetAttr.Call(hwnd, 20, uintptr(unsafe.Pointer(&v)), 4)
	pDwmSetAttr.Call(hwnd, 19, uintptr(unsafe.Pointer(&v)), 4)
}

func (a *App) themeFilePath() string {
	dir := dataDir()
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "theme.txt")
}

func (a *App) loadThemeMode() themeMode {
	p := a.themeFilePath()
	if p == "" {
		return modeSystem
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return modeSystem
	}
	return parseThemeMode(strings.TrimSpace(string(b)))
}

func (a *App) saveThemeMode() {
	p := a.themeFilePath()
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	val := "system"
	switch currentThemeMode {
	case modeLight:
		val = "light"
	case modeDark:
		val = "dark"
	}
	_ = os.WriteFile(p, []byte(val+"\n"), 0o644)
}

func (a *App) applyThemeRuntime(invalidate bool) {
	applyTheme(currentThemeMode, systemPrefersLight())
	if a.hwnd != 0 {
		setDarkTitleBar(a.hwnd, themeIsDark(currentThemeMode, systemPrefersLight()))
	}
	if invalidate && a.hwnd != 0 {
		pInvalidateRect.Call(a.hwnd, 0, 0)
	}
}
