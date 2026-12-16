//go:build windows

package app

import (
	"syscall"
	"unsafe"
)

// Win32 声明。所有坐标默认是 96dpi 下的逻辑像素，绘制时统一乘 scale。

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	pRegisterClassExW = user32.NewProc("RegisterClassExW")
	pCreateWindowExW  = user32.NewProc("CreateWindowExW")
	pDefWindowProcW   = user32.NewProc("DefWindowProcW")
	pShowWindow       = user32.NewProc("ShowWindow")
	pUpdateWindow     = user32.NewProc("UpdateWindow")
	pGetMessageW      = user32.NewProc("GetMessageW")
	pTranslateMessage = user32.NewProc("TranslateMessage")
	pDispatchMessageW = user32.NewProc("DispatchMessageW")
	pPostQuitMessage  = user32.NewProc("PostQuitMessage")
	pPostMessageW     = user32.NewProc("PostMessageW")
	pSendMessageW     = user32.NewProc("SendMessageW")
	pGetClientRect    = user32.NewProc("GetClientRect")
	pInvalidateRect   = user32.NewProc("InvalidateRect")
	pBeginPaint       = user32.NewProc("BeginPaint")
	pEndPaint         = user32.NewProc("EndPaint")
	pLoadCursorW      = user32.NewProc("LoadCursorW")
	pLoadImageW       = user32.NewProc("LoadImageW")
	pSetCursor        = user32.NewProc("SetCursor")
	pMessageBoxW      = user32.NewProc("MessageBoxW")
	pDrawTextW        = user32.NewProc("DrawTextW")
	pFillRect         = user32.NewProc("FillRect")
	pSetTimer         = user32.NewProc("SetTimer")
	pKillTimer        = user32.NewProc("KillTimer")
	pGetDpiForWindow  = user32.NewProc("GetDpiForWindow")
	pMonitorFromWnd   = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfoW  = user32.NewProc("GetMonitorInfoW")
	pAdjustWindowRect = user32.NewProc("AdjustWindowRectEx")
	pSetForeground    = user32.NewProc("SetForegroundWindow")
	pFindWindowW      = user32.NewProc("FindWindowW")
	pMoveWindow       = user32.NewProc("MoveWindow")
	pSetCapture       = user32.NewProc("SetCapture")
	pReleaseCapture   = user32.NewProc("ReleaseCapture")
	pGetKeyState      = user32.NewProc("GetKeyState")
	pSetFocus         = user32.NewProc("SetFocus")
	pGetFocus         = user32.NewProc("GetFocus")
	pGetDC            = user32.NewProc("GetDC")
	pReleaseDC        = user32.NewProc("ReleaseDC")
	pScreenToClient   = user32.NewProc("ScreenToClient")
	pGetCursorPos     = user32.NewProc("GetCursorPos")
	pGetForeground    = user32.NewProc("GetForegroundWindow")
	pSetWindowPos     = user32.NewProc("SetWindowPos")
	pSetProcessDpi    = user32.NewProc("SetProcessDpiAwarenessContext")
	pSystemParameters = user32.NewProc("SystemParametersInfoW")

	// DragAcceptFiles / DragQueryFileW / DragFinish 都在 shell32，放 user32 会在第一次调用时找不到导出而崩溃
	pDragAcceptFiles = shell32.NewProc("DragAcceptFiles")
	pDragQueryFileW  = shell32.NewProc("DragQueryFileW")
	pDragFinish      = shell32.NewProc("DragFinish")
	pShellExecuteW   = shell32.NewProc("ShellExecuteW")
	pSHBrowseFolder  = shell32.NewProc("SHBrowseForFolderW")
	pSHGetPathFromID = shell32.NewProc("SHGetPathFromIDListW")

	pOpenClipboard    = user32.NewProc("OpenClipboard")
	pCloseClipboard   = user32.NewProc("CloseClipboard")
	pGetClipboardData = user32.NewProc("GetClipboardData")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	pGlobalSize       = kernel32.NewProc("GlobalSize")

	pCreateMutexW    = kernel32.NewProc("CreateMutexW")
	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	pMsgWait         = kernel32.NewProc("MsgWaitForMultipleObjects")

	pCreateFontW      = gdi32.NewProc("CreateFontW")
	pSetBkMode        = gdi32.NewProc("SetBkMode")
	pSetTextColor     = gdi32.NewProc("SetTextColor")
	pCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
	pCreatePen        = gdi32.NewProc("CreatePen")
	pSelectObject     = gdi32.NewProc("SelectObject")
	pDeleteObject     = gdi32.NewProc("DeleteObject")
	pRoundRect        = gdi32.NewProc("RoundRect")
	pRectangle        = gdi32.NewProc("Rectangle")
	pLineTo           = gdi32.NewProc("LineTo")
	pMoveToEx         = gdi32.NewProc("MoveToEx")
	pEllipse          = gdi32.NewProc("Ellipse")
	pCreateCompatDC   = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatBmp  = gdi32.NewProc("CreateCompatibleBitmap")
	pCreateDIBSection = gdi32.NewProc("CreateDIBSection")
	pDeleteDC         = gdi32.NewProc("DeleteDC")
	pBitBlt           = gdi32.NewProc("BitBlt")
	pStretchBlt       = gdi32.NewProc("StretchBlt")
	pSetStretchMode   = gdi32.NewProc("SetStretchBltMode")
	pGetObjectW       = gdi32.NewProc("GetObjectW")
	pGetTextExtent    = gdi32.NewProc("GetTextExtentPoint32W")
	pSaveDC           = gdi32.NewProc("SaveDC")
	pRestoreDC        = gdi32.NewProc("RestoreDC")
	pIntersectClip    = gdi32.NewProc("IntersectClipRect")
	pDestroyWindow    = user32.NewProc("DestroyWindow")
	pShowCursor       = user32.NewProc("ShowCursor")

	pGetOpenFileNameW = comdlg32.NewProc("GetOpenFileNameW")
	pDwmSetAttr       = dwmapi.NewProc("DwmSetWindowAttribute")
	pCoInitializeEx   = ole32.NewProc("CoInitializeEx")

	// 选文件夹对话框（SHBrowseForFolder）建好后补上最大化按钮用
	pEnumWindows        = user32.NewProc("EnumWindows")
	pGetWindowThreadPid = user32.NewProc("GetWindowThreadProcessId")
	pGetClassNameW      = user32.NewProc("GetClassNameW")
	pIsWindowVisible    = user32.NewProc("IsWindowVisible")
	pGetWindowLongPtrW  = user32.NewProc("GetWindowLongPtrW")
	pSetWindowLongPtrW  = user32.NewProc("SetWindowLongPtrW")
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	wsExAppWindow      = 0x00040000

	csHRedraw = 0x0002
	csVRedraw = 0x0001

	idcArrow = 32512
	idcHand  = 32649
	idcIBeam = 32513

	swShow = 5

	swpNoZOrder = 0x0004

	psSolid = 0
	nullPen = 8

	dtLeft        = 0x00000000
	dtCenter      = 0x00000001
	dtRight       = 0x00000002
	dtVCenter     = 0x00000004
	dtWordBreak   = 0x00000010
	dtSingleLine  = 0x00000020
	dtNoPrefix    = 0x00000800
	dtEndEllipsis = 0x00008000

	wmCreate        = 0x0001
	wmDestroy       = 0x0002
	wmSize          = 0x0005
	wmPaint         = 0x000F
	wmClose         = 0x0010
	wmQuit          = 0x0012
	wmEraseBkgnd    = 0x0014
	wmSetCursor     = 0x0020
	wmGetMinMaxInfo = 0x0024
	wmTimer         = 0x0113
	wmKeyDown       = 0x0100
	wmKeyUp         = 0x0101
	wmChar          = 0x0102
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201
	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmMouseWheel    = 0x020A
	wmDropFiles     = 0x0233
	wmDpiChanged    = 0x02E0
	wmApp           = 0x8000

	mbOK          = 0x00000000
	mbYesNo       = 0x00000004
	mbYesNoCancel = 0x00000003
	mbIconInfo    = 0x00000040
	mbIconWarn    = 0x00000030
	mbIconQuest   = 0x00000020
	mbDefButton2  = 0x00000100
	idCancel      = 2
	idYes         = 6
	idNo          = 7

	vkLeft    = 0x25
	vkRight   = 0x27
	vkHome    = 0x24
	vkEnd     = 0x23
	vkShift   = 0x10
	vkLButton = 0x01
	vkCtrl    = 0x11
	vkC       = 0x43
	vkEsc     = 0x1B
	vkDel     = 0x2E
	vkBack    = 0x08
	vkReturn  = 0x0D

	halftone   = 4
	srccopy    = 0x00CC0020
	captureBlt = 0x40000000
)

type point struct{ X, Y int32 }

type rect struct{ Left, Top, Right, Bottom int32 }

func (r rect) w() int32 { return r.Right - r.Left }
func (r rect) h() int32 { return r.Bottom - r.Top }
func (r rect) in(x, y int32) bool {
	return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

// intersect 取交集，用来把命中区裁到可见视口里
func (r rect) intersect(o rect) rect {
	if o.Left > r.Left {
		r.Left = o.Left
	}
	if o.Top > r.Top {
		r.Top = o.Top
	}
	if o.Right < r.Right {
		r.Right = o.Right
	}
	if o.Bottom < r.Bottom {
		r.Bottom = o.Bottom
	}
	return r
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type msgStruct struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     rect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type minMaxInfo struct {
	PtReserved     point
	PtMaxSize      point
	PtMaxPosition  point
	PtMinTrackSize point
	PtMaxTrackSize point
}

type monitorInfo struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
}

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

type sizeS struct{ CX, CY int32 }

type openFileName struct {
	StructSize    uint32
	Owner         uintptr
	Instance      uintptr
	Filter        *uint16
	CustomFilter  *uint16
	MaxCustFilter uint32
	FilterIndex   uint32
	File          *uint16
	MaxFile       uint32
	FileTitle     *uint16
	MaxFileTitle  uint32
	InitialDir    *uint16
	Title         *uint16
	Flags         uint32
	FileOffset    uint16
	FileExt       uint16
	DefExt        *uint16
	CustData      uintptr
	Hook          uintptr
	TemplateName  *uint16
	Reserved      uintptr
	Reserved2     uint32
	FlagsEx       uint32
}

type browseInfo struct {
	Owner       uintptr
	Root        uintptr
	DisplayName *uint16
	Title       *uint16
	Flags       uint32
	Callback    uintptr
	Param       uintptr
	Image       int32
}

func utf16p(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

// rgb 打包成 COLORREF（0x00BBGGRR）
func rgb(r, g, b uint32) uint32 { return r | g<<8 | b<<16 }

func messageBox(title, text string) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16p(text))), uintptr(unsafe.Pointer(utf16p(title))), mbOK|mbIconInfo)
}

func askYesNo(title, text string) bool {
	r, _, _ := pMessageBoxW.Call(0, uintptr(unsafe.Pointer(utf16p(text))),
		uintptr(unsafe.Pointer(utf16p(title))), mbYesNo|mbIconWarn)
	return int(r) == idYes
}

// askYesNoCancel 挂在窗口上的三选一询问：返回 idYes / idNo / idCancel。
// 默认按钮放在第二个（「否」），误按回车不会直接覆盖文件。
func (a *App) askYesNoCancel(title, text string) int {
	r, _, _ := pMessageBoxW.Call(a.hwnd, uintptr(unsafe.Pointer(utf16p(text))),
		uintptr(unsafe.Pointer(utf16p(title))), mbYesNoCancel|mbIconQuest|mbDefButton2)
	return int(r)
}

func openPath(p string) {
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(utf16p("open"))),
		uintptr(unsafe.Pointer(utf16p(p))), 0, 0, swShow)
}

func revealPath(p string) {
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(utf16p("open"))),
		uintptr(unsafe.Pointer(utf16p("explorer.exe"))),
		uintptr(unsafe.Pointer(utf16p("/select,"+p))), 0, swShow)
}

const cfUnicodeText = 13

// clipboardText 读剪贴板里的纯文本；剪贴板打不开或没有文本时返回空串
func clipboardText() string {
	r, _, _ := pOpenClipboard.Call(0)
	if r == 0 {
		return ""
	}
	defer pCloseClipboard.Call()
	h, _, _ := pGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return ""
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return ""
	}
	defer pGlobalUnlock.Call(h)
	// 按实际分配大小取，最多看 32K 个 UTF-16 单元
	n, _, _ := pGlobalSize.Call(h)
	units := int(n / 2)
	if units <= 0 {
		return ""
	}
	if units > 1<<15 {
		units = 1 << 15
	}
	buf := unsafe.Slice((*uint16)(unsafe.Pointer(p)), units)
	return syscall.UTF16ToString(buf)
}

// lbuttonDown 左键是否还按着（用来兜住「按下去没松手」的假按下状态）
func lbuttonDown() bool {
	r, _, _ := pGetKeyState.Call(vkLButton)
	return int16(r) < 0
}

func shiftDown() bool {
	r, _, _ := pGetKeyState.Call(vkShift)
	return int16(r) < 0
}

func ctrlDown() bool {
	r, _, _ := pGetKeyState.Call(vkCtrl)
	return int16(r) < 0
}

func setDpiAware() {
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
	if pSetProcessDpi.Find() == nil {
		pSetProcessDpi.Call(^uintptr(3))
	}
}
