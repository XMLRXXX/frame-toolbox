//go:build windows

package app

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"tinytools/frame-toolbox/internal/ffmpeg"
)

const appTitle = "FrameToolbox 本地工具箱"

var winClass = "FrameToolboxNativeWnd"

var appVersion = "dev"

var (
	mainWindow  uintptr
	mutexHandle uintptr
	wndProcRef  uintptr
	theApp      *App
)

type Frame struct {
	Time float64
	Num  int
	Img  *bitmap
	Raw  []byte
	Ext  string
	Sel  bool

	// 网格缩略图缓存：尺寸变了才重缩，滚动时直接 1:1 贴，避免每帧 StretchBlt 大图
	Thumb          *bitmap
	ThumbW, ThumbH int32
}

// free 释放这一帧占用的位图（原图 + 缩略图缓存）
func (f *Frame) free() {
	if f == nil {
		return
	}
	if f.Thumb != nil {
		f.Thumb.free()
		f.Thumb = nil
	}
	if f.Img != nil {
		f.Img.free()
	}
}

// sheetResult 缩略图拼图 + 实际有画面的格数 + 采样率
type sheetResult struct {
	bm  *bitmap
	n   int32
	fps float64
}

type QueueItem struct {
	Path  string
	Name  string
	State string // idle / run / done / fail
	Msg   string
	Out   string
	Count int
}

type hit struct {
	ID   string
	R    rect
	Cur  int32 // 0 箭头 1 手 2 文本
	Data string
	Tip  string // 非空表示悬停在这个区域时显示完整文本提示
}

type App struct {
	hwnd  uintptr
	scale float64
	W, H  int32 // 客户区物理像素

	// 视频
	path  string
	name  string
	info  ffmpeg.Info
	ready bool

	// 预览
	curBmp  *bitmap
	curAt   float64
	curSeq  int
	wantT   float64
	pending bool

	// 缩略图带（拖动时零延迟预览）
	sheet    *bitmap
	sheetCol int32
	sheetDur float64
	sheetOK  bool
	sheetN   int32   // 拼图里真正有画面的格数（1..60）
	sheetFPS float64 // 拼图的采样率，用来把时间换算成格子

	// 参数
	mode     string
	modeVal  string // 输入框文本
	timeText string
	format   string
	sizeSel  int // 0 原始 1 1920 2 1280
	fpsSel   int // 0=30 1=60 2=24 3=25

	// 时间区间（都为零表示全片）
	rangeIn    float64
	rangeOut   float64
	rangeTrack rect // 双滑块轨道的位置，绘制时记下来给鼠标用

	// 关键帧（I 帧）时间表
	keyPts  []float64
	keyFor  string
	keyBusy int32
	keyErr  string

	// 结果
	frames []*Frame
	snap   []*Frame
	seqNum int

	// 队列
	queue     []*QueueItem
	queueRun  bool
	queueStop int32

	// 交互
	hits      []hit
	hover     string
	press     string // 按下中的控件 id，松手清掉（给按钮做「按进去」的样子）
	mouseX    int32
	mouseY    int32
	drag      string
	dragDX    int32
	scroll    int32
	scrollMax int32
	hitOY     int32 // 生成命中区时的纵向滚动偏移，必须与绘制用的 g.oy 一致
	hitClip   rect  // 命中区裁剪框（网格视口），防止滚出视口的卡片盖住头部按钮
	hitClipOn bool
	drawN     int32
	caret     int32
	focus     string
	toast     string
	toastAt   time.Time
	busy      string // 正在跑的批量，空表示空闲
	stopping  bool   // 批量已请求取消，等 goroutine 收尾
	progCur   int32
	progMax   int32

	// 并发
	mu        sync.Mutex
	batchStop int32
	batchDone int32

	// 调试截图
	shotPath string
	shotAt   time.Time
	shotDone bool
	// 自动演练：正常消息循环里跑一段交互再截图
	livePath    string
	tickN       int
	picking     bool
	pendingOpen string

	// 视图
	ovN        int32 // 概览带当前分了几段，点击换算时间要用
	tab        string
	gridScroll int32
	gridMax    int32
	buf        *bitmap
	gfx        *gfx
	ffReady    bool

	// 异步
	reqCh    chan frameReq
	resCh    chan frameRes
	sheetCh  chan string
	sheetRes chan *sheetResult
	repaint  chan struct{}

	// 工具箱
	view        string // "" 抽帧页 / "home" 首页 / "tool" 工具页
	cat         string // 首页分类筛选：all / video / audio / image / doc
	homeScroll  int32
	homeMax     int32
	ts          *toolState
	toolCh      chan toolMsg
	sliderTrack rect
	tprevCh     chan tprevReq
	tprevRes    chan tprevMsg
	tprevGen    int
	tkeyCh      chan tkeyReq
	tkeyRes     chan tkeyRes
}

type frameReq struct {
	seq    int
	t      float64
	path   string
	maxW   int
	format string
}

type frameRes struct {
	seq int
	t   float64
	raw []byte
	err error
}

/* ---------------- 入口 ---------------- */

func Run(version string, args []string) {
	// 窗口、定时器、消息循环必须在同一个 OS 线程上，Go 默认会把 goroutine
	// 在系统线程之间搬，一旦搬走 GetMessage 就等在另一个空队列上，窗口永远收不到消息。
	runtime.LockOSThread()

	appVersion = version
	releaseStage = calcStage(version)
	if strings.Contains(version, "-") {
		winClass = "FrameToolboxNativeWnd_" + version
	}
	logf("run() enter, args=%v", args)

	setDpiAware()
	// BIF_NEWDIALOGSTYLE 的新版文件夹对话框要求调用线程先初始化 COM（单线程套间）
	pCoInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED

	if !singleInstance() {
		logf("another instance is running, exit")
		return
	}

	logf("building app state")
	a := &App{
		mode:     "sec",
		modeVal:  "1",
		timeText: "1, 3, 5",
		format:   "png",
		sizeSel:  1,
		fpsSel:   0,
		reqCh:    make(chan frameReq, 4),
		resCh:    make(chan frameRes, 4),
		sheetCh:  make(chan string, 1),
		sheetRes: make(chan *sheetResult, 1),
		repaint:  make(chan struct{}, 1),
		toolCh:   make(chan toolMsg, 128),
		tprevCh:  make(chan tprevReq, 32),
		tprevRes: make(chan tprevMsg, 32),
		tkeyCh:   make(chan tkeyReq, 4),
		tkeyRes:  make(chan tkeyRes, 4),
		cat:      "all",
	}
	theApp = a

	ffmpeg.DataDir = dataDir
	if len(args) >= 2 {
		if args[0] == "--probe" {
			st := time.Now()
			info := ffmpeg.Probe(args[1])
			logf("cli probe %v: %+v", time.Since(st).Round(time.Millisecond), info)
			return
		}
		if args[0] == "--zip" && len(args) >= 3 {
			info := ffmpeg.Probe(args[1])
			if !info.OK {
				logf("cli zip probe fail: %s", info.Err)
				return
			}
			plan := ffmpeg.BuildPlan("sec", 2, "", info.Duration, info.FPS)
			var buf bytes.Buffer
			zw := zip.NewWriter(&buf)
			n := 0
			st := time.Now()
			for _, t := range plan {
				raw, err := ffmpeg.Frame(args[1], t, 1920, "png")
				if err != nil {
					logf("cli zip frame %.1f err=%v", t, err)
					continue
				}
				w, err := zw.Create(fmt.Sprintf("demo_%06d.png", n))
				if err == nil {
					_, _ = w.Write(raw)
					n++
				}
			}
			_ = zw.Close()
			dst := filepath.Join(args[2], "cli_test.zip")
			werr := os.WriteFile(dst, buf.Bytes(), 0o644)
			logf("cli zip frames=%d bytes=%d took=%v wErr=%v path=%s", n, buf.Len(), time.Since(st).Round(time.Millisecond), werr, dst)
			return
		}
		if args[0] == "--job" && len(args) >= 2 {
			ffmpeg.HideWin = ffmpeg.HideWindow
			a.toolCh = make(chan toolMsg, 4096)
			runCliJob(a, args[1], args[2:])
			return
		}
		if args[0] == "--frame" {
			t := 1.0
			if len(args) >= 3 {
				if v, err := strconv.ParseFloat(args[2], 64); err == nil {
					t = v
				}
			}
			if len(args) < 2 {
				logf("cli frame: 缺少视频路径")
				return
			}
			out := ""
			if len(args) >= 4 {
				out = args[3]
			} else {
				base := strings.TrimSuffix(filepath.Base(args[1]), filepath.Ext(args[1]))
				out = filepath.Join(filepath.Dir(args[1]), fmt.Sprintf("%s_%.1fs.png", base, t))
			}
			st := time.Now()
			raw, err := ffmpeg.Frame(args[1], t, 4096, "png")
			if err != nil {
				logf("cli frame %v: err=%v", time.Since(st).Round(time.Millisecond), err)
				return
			}
			werr := os.WriteFile(out, raw, 0o644)
			logf("cli frame %v: bytes=%d wErr=%v path=%s", time.Since(st).Round(time.Millisecond), len(raw), werr, out)
			return
		}
	}

	ffmpeg.HideWin = ffmpeg.HideWindow
	a.ffReady = ffmpeg.Ready()

	go a.frameWorker()
	go a.sheetWorker()
	go a.toolPreviewWorker()
	go a.toolKeyWorker()

	logf("registering window class")
	hInst, _, _ := pGetModuleHandle.Call(0)
	proc := syscall.NewCallback(wndProc)
	wndProcRef = proc
	icon, _, _ := pLoadImageW.Call(hInst, 1, 1, 0, 0, 0x00008040)

	cls := wndClassEx{
		Style:      csHRedraw | csVRedraw,
		WndProc:    proc,
		Instance:   hInst,
		Icon:       icon,
		IconSm:     icon,
		Cursor:     mustCursor(idcArrow),
		Background: 0,
	}
	cls.Size = uint32(unsafe.Sizeof(cls))
	cname := utf16p(winClass)
	cls.ClassName = cname
	if r, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&cls))); r == 0 {
		messageBox("FrameToolbox", "窗口类注册失败，程序无法启动。")
		return
	}

	var files []string
	shot := ""
	live := ""
	viewArg := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--shot":
			if i+1 < len(args) {
				shot = args[i+1]
				i++
			}
		case "--live":
			if i+1 < len(args) {
				live = args[i+1]
				i++
			}
		case "--view":
			if i+1 < len(args) {
				viewArg = args[i+1]
				i++
			}
		default:
			files = append(files, args[i])
		}
	}
	if viewArg == "home" {
		a.view = "home"
	} else if viewArg != "" && viewArg != "grab" {
		a.view = "tool"
		a.ts = newToolState(viewArg)
		if len(files) > 0 {
			a.ts.files = files
			a.ts.meta = fileMeta(files[0])
		}
	}
	a.shotPath = shot
	a.livePath = live
	if len(files) == 0 && viewArg == "" {
		a.view = "home"
	}

	logf("creating window")
	title := utf16p(appTitle)
	hwnd, _, _ := pCreateWindowExW.Call(
		wsExAppWindow, uintptr(unsafe.Pointer(cname)), uintptr(unsafe.Pointer(title)),
		wsOverlappedWindow, 0, 0, 1200, 800, 0, 0, hInst, 0)
	if hwnd == 0 {
		messageBox("FrameToolbox", "窗口创建失败，程序无法启动。")
		return
	}
	logf("window created %#x", hwnd)
	a.hwnd = hwnd
	mainWindow = hwnd

	currentThemeMode = a.loadThemeMode()
	a.applyThemeRuntime(false)
	pDragAcceptFiles.Call(hwnd, 1, 0, 0, 0)

	a.scale = float64(dpiOf(hwnd)) / 96.0
	a.fitWindow()
	if a.ts != nil && len(a.ts.files) > 0 && a.shotPath == "" {
		a.startToolPreview(a.ts)
	}

	if a.shotPath != "" && a.livePath == "" {
		// 同步渲染一次并存图，用于自动验证界面，不进消息循环
		if len(files) > 0 && files[0] != "" && a.view == "" && a.ts == nil {
			a.loadSync(files[0])
		}
		if a.ts != nil && len(a.ts.files) > 0 {
			a.loadToolPreviewSync()
		}
		a.W, a.H = a.s(designW), a.s(designH)
		// 自动化验证用：FG_LOGICAL 指定的逻辑尺寸优先，方便截小窗口
		if v := os.Getenv("FG_LOGICAL"); v != "" {
			var fw, fh int
			if _, err := fmt.Sscanf(v, "%dx%d", &fw, &fh); err == nil && fw >= 800 && fh >= 500 {
				a.W, a.H = a.s(int32(fw)), a.s(int32(fh))
			}
		}
		if a.buf != nil {
			a.buf.free()
		}
		a.buf = newBitmap(a.W, a.H)
		// 自动截图验证提示时，可指定悬停命中和鼠标逻辑坐标（FT_HOVER=tip:header:name FT_MOUSE=200,40）
		if v := os.Getenv("FT_HOVER"); v != "" {
			a.hover = v
		}
		if v := os.Getenv("FT_MOUSE"); v != "" {
			var mx, my int
			if _, err := fmt.Sscanf(v, "%d,%d", &mx, &my); err == nil {
				a.mouseX, a.mouseY = int32(mx), int32(my)
			}
		}
		if a.buf != nil {
			g := newGfx(a.buf.dc, a.scale)
			a.draw(g)
			a.saveShot()
		}
		logf("render done")
		return
	}

	logf("about to show window")
	pShowWindow.Call(hwnd, swShow)
	pUpdateWindow.Call(hwnd)
	pSetForeground.Call(hwnd)
	pSetTimer.Call(hwnd, 1, 40, 0)
	if len(files) > 0 && files[0] != "" && a.view == "" && a.ts == nil {
		logf("queue open from argv: %s", files[0])
		a.pendingOpen = files[0]
	}

	logf("=== start v%s", version)

	var m msgStruct
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	logf("window closed")
}

func mustCursor(id uintptr) uintptr {
	c, _, _ := pLoadCursorW.Call(0, id)
	return c
}

func (a *App) darkTitleBar() {
	one := int32(1)
	hr, _, _ := pDwmSetAttr.Call(a.hwnd, 20, uintptr(unsafe.Pointer(&one)), 4)
	if hr != 0 {
		pDwmSetAttr.Call(a.hwnd, 19, uintptr(unsafe.Pointer(&one)), 4)
	}
}

func (a *App) s(v int32) int32 { return int32(float64(v)*a.scale + 0.5) }

func (a *App) lx(v int32) int32 { return int32(float64(v) / a.scale) }
func (a *App) ly(v int32) int32 { return int32(float64(v) / a.scale) }

func (a *App) fitWindow() {
	var mi monitorInfo
	mi.Size = uint32(unsafe.Sizeof(mi))
	hmon, _, _ := pMonitorFromWnd.Call(a.hwnd, 2) // MONITOR_DEFAULTTONEAREST
	if r, _, _ := pGetMonitorInfoW.Call(hmon, uintptr(unsafe.Pointer(&mi))); r == 0 {
		mi.Work = rect{0, 0, 1920, 1080}
	}
	wa := mi.Work
	cw, ch := a.s(designW), a.s(designH)
	// 自动化测试用：FG_LOGICAL=1440x940 强制按逻辑尺寸建窗，跳过按工作区收缩
	if v := os.Getenv("FG_LOGICAL"); v != "" {
		var fw, fh int
		if _, err := fmt.Sscanf(v, "%dx%d", &fw, &fh); err == nil && fw >= 800 && fh >= 500 {
			cw, ch = a.s(int32(fw)), a.s(int32(fh))
			var wr rect
			wr.Right, wr.Bottom = cw, ch
			pAdjustWindowRect.Call(uintptr(unsafe.Pointer(&wr)), wsOverlappedWindow, 0, 0)
			pMoveWindow.Call(a.hwnd, uintptr(wa.Left+4), uintptr(wa.Top+4), uintptr(wr.w()), uintptr(wr.h()), 1)
			return
		}
	}
	maxW := wa.w() - a.s(60)
	maxH := wa.h() - a.s(90)
	if cw > maxW {
		cw = maxW
	}
	if ch > maxH {
		ch = maxH
	}
	if cw < a.s(1180) {
		cw = a.s(1180)
	}
	if ch < a.s(860) {
		ch = a.s(860)
	}
	var wr rect
	wr.Right, wr.Bottom = cw, ch
	pAdjustWindowRect.Call(uintptr(unsafe.Pointer(&wr)), wsOverlappedWindow, 0, 0)
	w, h := wr.w(), wr.h()
	x := wa.Left + (wa.w()-w)/2
	y := wa.Top + (wa.h()-h)/2
	if y < wa.Top {
		y = wa.Top
	}
	pMoveWindow.Call(a.hwnd, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 1)
}

func dpiOf(hwnd uintptr) uint32 {
	if d, _, _ := pGetDpiForWindow.Call(hwnd); d >= 96 {
		return uint32(d)
	}
	return 96
}

/* ---------------- 单实例 ---------------- */

func singleInstance() bool {
	lockName := "Local\\FrameToolbox_SingleInstance_9C1"
	if strings.Contains(appVersion, "-") {
		lockName += "_" + appVersion
	}
	name := utf16p(lockName)
	h, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return true
	}
	if errno, ok := err.(syscall.Errno); ok && errno == 183 { // ERROR_ALREADY_EXISTS
		if w, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(utf16p(winClass))), 0); w != 0 {
			pShowWindow.Call(w, 9)
			pSetForeground.Call(w)
		}
		return false
	}
	mutexHandle = h
	return true
}

/* ---------------- 窗口过程 ---------------- */

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	a := theApp
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		if a != nil {
			a.paint()
		}
		return 0
	case wmSize:
		if a != nil {
			var r rect
			pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
			a.W, a.H = r.w(), r.h()
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmGetMinMaxInfo:
		if a != nil {
			mm := (*minMaxInfo)(unsafe.Pointer(lParam))
			// 右栏固定一列控件，矮于 860 就开始把「媒体信息」「假设帧率」挤掉，
			// 干脆把窗口下限卡到放得下为止，别让人拖出一块截断的界面
			mm.PtMinTrackSize.X = a.s(1180)
			mm.PtMinTrackSize.Y = a.s(860)
		}
		return 0
	case wmSettingChange, wmDwmColorChanged:
		if a != nil {
			if msg == wmDwmColorChanged || uintptr(lParam) == 0 || wParam == 0 {
				a.applyThemeRuntime(true)
			}
		}
		return 0
	case wmTimer:
		if a != nil {
			a.onTick()
		}
		return 0
	case wmApp:
		if a != nil {
			a.drainAsync()
		}
		return 0
	case wmMouseMove:
		if a != nil {
			a.onMouseMove(a.lx(mx(lParam)), a.ly(my(lParam)))
		}
		return 0
	case wmLButtonDown:
		if a != nil {
			a.onMouseDown(a.lx(mx(lParam)), a.ly(my(lParam)))
		}
		return 0
	case wmLButtonUp:
		if a != nil {
			a.onMouseUp(a.lx(mx(lParam)), a.ly(my(lParam)))
		}
		return 0
	case wmLButtonDblClk:
		if a != nil {
			a.onDblClick(a.lx(mx(lParam)), a.ly(my(lParam)))
		}
		return 0
	case wmMouseWheel:
		if a != nil {
			var pt point
			pt.X, pt.Y = mx(lParam), my(lParam)
			pScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
			delta := int32(int16(uint16(wParam>>16))) / 120
			a.onWheel(a.lx(pt.X), a.ly(pt.Y), delta)
		}
		return 0
	case wmKeyDown:
		if a != nil {
			a.onKey(int32(wParam))
		}
		return 0
	case wmChar:
		if a != nil {
			a.onChar(rune(wParam))
		}
		return 0
	case wmSetCursor:
		// 指到能点的地方换成手型；输入框留给系统 I 型光标
		if a != nil {
			var pt point
			pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
			pScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
			if h := a.hitAt(a.lx(pt.X), a.ly(pt.Y)); h != nil && h.ID != "input" && !strings.HasPrefix(h.ID, "t:txt:") {
				hand, _, _ := pLoadCursorW.Call(0, 32649) // IDC_HAND
				pSetCursor.Call(hand)
				return 1
			}
		}
		r, _, _ := pDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return r
	case wmDropFiles:
		if a != nil {
			a.onDrop(wParam)
		}
		return 0
	case wmDpiChanged:
		if a != nil {
			a.scale = float64(dpiOf(hwnd)) / 96.0
			pInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	case wmClose:
		pKillTimer.Call(hwnd, 1)
		pDestroyWindow.Call(hwnd)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

func mx(l uintptr) int32 { return int32(int16(uint16(l & 0xFFFF))) }
func my(l uintptr) int32 { return int32(int16(uint16((l >> 16) & 0xFFFF))) }

/* ---------------- 日志 ---------------- */

var logMu sync.Mutex

func dataDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	d := filepath.Join(base, "TinyTools", "FrameToolbox")
	_ = os.MkdirAll(d, 0o755)
	return d
}

func logf(format string, args ...any) {
	logMu.Lock()
	defer logMu.Unlock()
	d := dataDir()
	if d == "" {
		return
	}
	f, err := os.OpenFile(filepath.Join(d, "run.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	line := fmt.Sprintf("%s  %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
	_, _ = f.WriteString(line)
	if st, err := f.Stat(); err == nil && st.Size() > 512*1024 {
		// 日志太大就清一次，别无限长
		_ = os.Remove(filepath.Join(d, "run.log"))
	}
}

/* ---------------- 异步 ---------------- */

func (a *App) frameWorker() {
	for req := range a.reqCh {
		raw, err := ffmpeg.Frame(req.path, req.t, req.maxW, "jpg")
		select {
		case a.resCh <- frameRes{seq: req.seq, t: req.t, raw: raw, err: err}:
		default:
		}
		pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
	}
}

func (a *App) sheetWorker() {
	for p := range a.sheetCh {
		sr := buildSheet(p, a.info)
		select {
		case a.sheetRes <- sr:
		default:
			if sr != nil && sr.bm != nil {
				sr.bm.free()
			}
		}
		pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
	}
}

func (a *App) drainAsync() {
	for {
		select {
		case r := <-a.resCh:
			if r.err == nil && r.seq >= a.curSeq && a.ready {
				if bm := decodeToBitmap(r.raw); bm != nil {
					if a.curBmp != nil {
						a.curBmp.free()
					}
					a.curBmp = bm
					a.curAt = r.t
				}
			}
			continue
		default:
		}
		break
	}
	for {
		select {
		case m := <-a.toolCh:
			a.applyToolMsg(m)
			continue
		default:
		}
		break
	}
	for {
		select {
		case m := <-a.tprevRes:
			a.applyToolPrevMsg(m)
			continue
		default:
		}
		break
	}
	for {
		select {
		case r := <-a.tkeyRes:
			a.applyToolKeyRes(r)
			continue
		default:
		}
		break
	}
	if atomic.LoadInt32(&a.batchDone) == 1 {
		atomic.StoreInt32(&a.batchDone, 0)
		a.busy = ""
		a.stopping = false
	}
	select {
	case sr := <-a.sheetRes:
		if a.sheet != nil {
			a.sheet.free()
		}
		if sr != nil {
			a.sheet, a.sheetN, a.sheetFPS = sr.bm, sr.n, sr.fps
		} else {
			a.sheet, a.sheetN, a.sheetFPS = nil, 0, 0
		}
		a.sheetOK = a.sheet != nil
	default:
	}
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func (a *App) reqFrame(t float64) {
	if !a.ready {
		return
	}
	a.wantT = t
	if a.pending {
		return
	}
	a.pending = true
}

func (a *App) onTick() {
	if a.pendingOpen != "" && a.tickN >= 2 {
		p := a.pendingOpen
		a.pendingOpen = ""
		logf("open (deferred): %s", p)
		a.openVideo(p)
	}
	a.tickN++
	a.toolPreviewDebounce()
	if a.view == "" && a.ready && a.wantT != a.curAt {
		a.curSeq++
		req := frameReq{seq: a.curSeq, t: a.wantT, path: a.path, maxW: 1280, format: "jpg"}
		a.pending = false
		select {
		case a.reqCh <- req:
		default:
		}
	}
	if a.shotPath != "" && !a.shotDone && !a.shotAt.IsZero() && time.Now().After(a.shotAt) {
		a.shotDone = true
		a.saveShot()
	}
	// 按下态兜底：鼠标已经松了（比如 vkUp 丢在窗口外）就别一直亮着
	if a.press != "" && !lbuttonDown() {
		a.press = ""
		pInvalidateRect.Call(a.hwnd, 0, 0)
	}
	if a.toast != "" && time.Since(a.toastAt) > 2400*time.Millisecond {
		a.toast = ""
		pInvalidateRect.Call(a.hwnd, 0, 0)
	}
	if atomic.LoadInt32(&a.queueStop) == 1 {
		// 取消请求由队列自身检查
	}
}
