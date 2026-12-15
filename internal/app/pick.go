//go:build windows

package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	ofnAllowMulti = 0x00000200
	ofnExplorer   = 0x00080000
	ofnFileMust   = 0x00001000
	ofnPathMust   = 0x00000800
	ofnNoChange   = 0x00000008
	bifReturnOnly = 0x00000001
	bifEditBox    = 0x00000010 // BIF_EDITBOX：顶部带路径输入框
	bifNewDialog  = 0x00000040 // BIF_NEWDIALOGSTYLE：新版对话框，能拖边框改大小；要求先 CoInitializeEx

	bffmInitialized  = 1
	bffmSetSelection = 0x0467 // WM_USER + 103：BFFM_SETSELECTIONW

	gwlStyle        = 0xFFFFFFF0 // GWL_STYLE = -16（uintptr 用补码）
	wsMaximizeBox   = 0x00010000
	wsThickFrame    = 0x00040000
	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpFrameChanged = 0x0020
)

// 新版浏览文件夹对话框自带可拖拽的边框，但 Shell 没给它最大化按钮。
// SHBrowseForFolder 是模态的、跑在自己的消息循环里，主线程调它之后回不来，
// 所以另起一个 goroutine 轮询，等 "#32770" 对话框出现在本进程名下就补上 WS_MAXIMIZEBOX。
var (
	dlgEnumPid   uint32
	dlgEnumFound uintptr
	dlgEnumCB    = syscall.NewCallback(func(hwnd, lp uintptr) uintptr {
		var pid uint32
		pGetWindowThreadPid.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid != dlgEnumPid {
			return 1
		}
		if v, _, _ := pIsWindowVisible.Call(hwnd); v == 0 {
			return 1
		}
		var cls [32]uint16
		pGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&cls[0])), 32)
		if syscall.UTF16ToString(cls[:]) == "#32770" {
			dlgEnumFound = hwnd
			return 0
		}
		return 1
	})
)

func patchFolderDialog(stop <-chan struct{}) {
	dlgEnumPid = uint32(os.Getpid())
	t := time.NewTicker(25 * time.Millisecond)
	defer t.Stop()
	deadline := time.Now().Add(20 * time.Second)
	var foundAt time.Time
	for time.Now().Before(deadline) {
		select {
		case <-stop:
			return
		case <-t.C:
		}
		dlgEnumFound = 0
		pEnumWindows.Call(dlgEnumCB, 0)
		h := dlgEnumFound
		if h == 0 {
			continue
		}
		if foundAt.IsZero() {
			foundAt = time.Now()
		}
		st, _, _ := pGetWindowLongPtrW.Call(h, gwlStyle)
		// 壳先把窗口建出来，过一会儿才把样式换成新版（带 WS_THICKFRAME）。
		// 所以等到厚边框出现再补最大化位，否则补上的位可能被壳随后整段覆盖掉。
		if st&wsThickFrame != 0 {
			if st&wsMaximizeBox == 0 {
				pSetWindowLongPtrW.Call(h, gwlStyle, st|wsMaximizeBox)
				pSetWindowPos.Call(h, 0, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpFrameChanged)
				logf("pickFolder: dialog style 0x%X -> 0x%X (maximize box enabled)", st, st|wsMaximizeBox)
			}
			return
		}
		if time.Since(foundAt) > 3*time.Second {
			// 3 秒还没等到新版样式（理论上不会发生），有一把就补一把
			if st&wsMaximizeBox == 0 {
				pSetWindowLongPtrW.Call(h, gwlStyle, st|wsMaximizeBox)
				pSetWindowPos.Call(h, 0, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpFrameChanged)
				logf("pickFolder: fallback style 0x%X -> 0x%X", st, st|wsMaximizeBox)
			}
			return
		}
	}
}

// browseCallback 在文件夹对话框刚建好时把初始目录选中（wParam=TRUE 表示传的是路径字符串）
var browseCallback = syscall.NewCallback(func(hwnd, umsg, lp, data uintptr) uintptr {
	if umsg == bffmInitialized && data != 0 {
		pSendMessageW.Call(hwnd, bffmSetSelection, 1, data)
	}
	return 0
})

// pickVideo 弹选择文件框。multi=true 时支持多选并加入队列。
func (a *App) pickVideo(multi bool) {
	if a.picking {
		// 系统文件框是模态的，它跑自己的消息循环；手抖双击或连点会在这里重入，
		// 第二次调用拿不到对话框句柄，表现出来就是"点了没反应"。
		return
	}
	a.picking = true
	defer func() { a.picking = false }()

	buf := make([]uint16, 64*1024)
	flags := uint32(ofnExplorer | ofnFileMust | ofnPathMust | ofnNoChange)
	if multi {
		flags |= ofnAllowMulti
	}
	ofn := openFileName{
		Owner:     a.hwnd,
		Filter:    utf16p("视频文件\x00*.mp4;*.mov;*.mkv;*.avi;*.webm;*.flv;*.wmv;*.m4v;*.ts;*.mts\x00所有文件\x00*.*\x00\x00"),
		File:      &buf[0],
		MaxFile:   uint32(len(buf)),
		InitialDir: utf16p(""),
		Title:     utf16p("选择视频"),
		Flags:     flags,
	}
	ofn.StructSize = uint32(unsafe.Sizeof(ofn))
	r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return
	}
	paths := parseMulti(&buf[0])
	if len(paths) == 0 {
		return
	}
	if multi || len(paths) > 1 {
		a.addToQueue(paths)
		if !a.ready {
			a.openVideo(paths[0])
		}
		return
	}
	a.openVideo(paths[0])
}

// utf16zBuiltin 把字符串转成以 0 结尾的 UTF-16 指针（允许中间有 NUL，文件过滤器要用）
func utf16zBuiltin(s string) *uint16 {
	out := make([]uint16, 0, len(s)+2)
	for _, r := range s {
		if r < 0x10000 {
			out = append(out, uint16(r))
		} else {
			r -= 0x10000
			out = append(out, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
		}
	}
	out = append(out, 0)
	return &out[0]
}

// pickAnyFiles 通用选择文件框。filter 是 OPENFILENAME 格式的过滤器串（内含 \0 分隔），multi 支持多选。
func (a *App) pickAnyFiles(title, filter string, multi bool) []string {
	if a.picking {
		return nil
	}
	a.picking = true
	defer func() { a.picking = false }()

	buf := make([]uint16, 64*1024)
	flags := uint32(ofnExplorer | ofnFileMust | ofnPathMust | ofnNoChange)
	if multi {
		flags |= ofnAllowMulti
	}
	ofn := openFileName{
		Owner:      a.hwnd,
		Filter:     utf16zBuiltin(filter),
		File:       &buf[0],
		MaxFile:    uint32(len(buf)),
		InitialDir: utf16p(""),
		Title:      utf16p(title),
		Flags:      flags,
	}
	ofn.StructSize = uint32(unsafe.Sizeof(ofn))
	r, _, _ := pGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return nil
	}
	return parseMulti(&buf[0])
}

// parseMulti 解析 OPENFILENAME 的多选结果：目录\0文件1\0文件2\0\0
func parseMulti(p *uint16) []string {
	// 按 \0 拆分
	var parts []string
	start := 0
	buf := (*[1 << 20]uint16)(unsafe.Pointer(p))
	for i := 0; i < 1<<20; i++ {
		if buf[i] == 0 {
			if i == start {
				break
			}
			parts = append(parts, string(utf16Slice(buf[start:i])))
			start = i + 1
		}
	}
	if len(parts) == 0 {
		return nil
	}
	if len(parts) == 1 {
		return []string{parts[0]}
	}
	dir := parts[0]
	var out []string
	for _, f := range parts[1:] {
		out = append(out, filepath.Join(dir, f))
	}
	return out
}

func utf16Slice(s []uint16) []rune {
	var r []rune
	for _, v := range s {
		r = append(r, rune(v))
	}
	return r
}

// pickFolder 选一个文件夹。initDir 非空且存在时，对话框直接定位到那个目录。
func (a *App) pickFolder(title string, initDir string) string {
	buf := make([]uint16, 512)
	bi := browseInfo{
		Owner:       a.hwnd,
		DisplayName: &buf[0],
		Title:       utf16p(title),
		Flags:       bifReturnOnly | bifNewDialog | bifEditBox,
	}
	var keep *uint16
	if initDir != "" {
		if fi, err := os.Stat(initDir); err == nil && fi.IsDir() {
			keep = utf16p(initDir)
			bi.Callback = browseCallback
			bi.Param = uintptr(unsafe.Pointer(keep))
		}
	}
	stopWatch := make(chan struct{})
	go patchFolderDialog(stopWatch)
	pidl, lastErr, _ := pSHBrowseFolder.Call(uintptr(unsafe.Pointer(&bi)))
	close(stopWatch)
	runtime.KeepAlive(keep)
	if pidl == 0 {
		logf("pickFolder: SHBrowseForFolder returned 0, lastErr=%d", lastErr)
		return ""
	}
	logf("pickFolder: got pidl ok")
	var pathBuf [1024]uint16
	ok, _, _ := pSHGetPathFromID.Call(pidl, uintptr(unsafe.Pointer(&pathBuf[0])))
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(pathBuf[:])
}

// onDrop 接收资源管理器拖进来的文件
func (a *App) onDrop(hdrop uintptr) {
	n, _, _ := pDragQueryFileW.Call(hdrop, 0xFFFFFFFF, 0, 0)
	count := int(n)
	var all []string
	for i := 0; i < count; i++ {
		buf := make([]uint16, 1024)
		pDragQueryFileW.Call(hdrop, uintptr(i), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		p := syscall.UTF16ToString(buf)
		if p != "" {
			all = append(all, p)
		}
	}
	pDragFinish.Call(hdrop)
	if len(all) == 0 {
		return
	}
	// 工具页：按当前工具能接受的文件类型填入文件区
	if a.view == "tool" && a.ts != nil {
		st := a.ts
		sp := specOf(st.id)
		if sp == nil {
			return
		}
		if st.running {
			a.showToast("任务进行中，先取消再换文件")
			return
		}
		var good []string
		for _, p := range all {
			if acceptMatch(sp.accept, p) {
				good = append(good, p)
			}
		}
		if len(good) == 0 {
			a.showToast("文件类型不符：需要" + acceptInfo(sp.accept).title[2:])
			return
		}
		if len(good) != len(all) {
			a.showToast(fmt.Sprintf("已忽略 %d 个不支持的文件夹或文件", len(all)-len(good)))
		}
		a.setToolFiles(good, len(st.files) > 0)
		return
	}
	// 抽帧页 / 首页：只认视频
	var paths []string
	for _, p := range all {
		if isVideo(p) {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		a.showToast("拖进来的文件里没有视频")
		return
	}
	if len(paths) == 1 {
		a.openVideo(paths[0])
		return
	}
	a.addToQueue(paths)
	a.openVideo(paths[0])
}

func isVideo(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".mp4", ".mov", ".mkv", ".avi", ".webm", ".flv", ".wmv", ".m4v", ".ts", ".mts", ".mpg", ".mpeg", ".3gp":
		return true
	}
	return false
}