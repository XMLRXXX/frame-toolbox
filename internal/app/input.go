//go:build windows

package app

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func (a *App) onMouseMove(x, y int32) {
	a.mouseX, a.mouseY = x, y

	// 工具箱：拖滑块 / 首页滚动条 / 文件列表滚动条 / 预览时间轴与区间手柄
	if a.drag == "tslider" {
		a.toolSliderTo(x)
		return
	}
	if a.drag == "tfilm" {
		a.toolScrubTo(x)
		return
	}
	if a.drag == "t:r:in" || a.drag == "t:r:out" {
		a.hover = a.drag
		a.toolRangeDragTo(a.drag, x)
		return
	}
	if a.drag == "homebar" {
		a.homeScrollTo(y)
		return
	}
	if a.drag == "tlistbar" {
		a.toolListBarTo(y)
		return
	}
	// 拖动时间轴
	if a.drag == "timeline" {
		a.scrubTo(x)
		return
	}
	// 拖动区间的两个柄
	if a.drag == "range:in" || a.drag == "range:out" {
		a.hover = a.drag
		a.rangeDragTo(a.drag, x)
		return
	}
	// 拖动滚动条
	if a.drag == "gridbar" {
		a.scrollGridBar(y)
		return
	}

	h := a.hitAt(x, y)
	prev := a.hover
	if h != nil {
		a.hover = h.ID
	} else {
		a.hover = ""
	}
	if prev != a.hover {
		pInvalidateRect.Call(a.hwnd, 0, 0)
	}
}

func (a *App) onMouseDown(x, y int32) {
	h := a.hitAt(x, y)
	if h == nil {
		logf("click miss %d,%d hits=%d", x, y, len(a.hits))
		a.focus = ""
		return
	}
	logf("click %s at %d,%d", h.ID, x, y)
	a.press = h.ID
	pInvalidateRect.Call(a.hwnd, 0, 0)
	if strings.HasPrefix(h.ID, "t:txt:") {
		a.focus = "t:" + h.ID[6:]
		pSetFocus.Call(a.hwnd)
		pInvalidateRect.Call(a.hwnd, 0, 0)
		return
	}
	if h.ID == "t:slider" {
		a.drag = "tslider"
		pSetCapture.Call(a.hwnd)
		a.toolSliderTo(x)
		return
	}
	if h.ID == "homebar" {
		a.drag = "homebar"
		pSetCapture.Call(a.hwnd)
		a.homeScrollTo(y)
		return
	}
	if h.ID == "t:listbar" {
		a.drag = "tlistbar"
		pSetCapture.Call(a.hwnd)
		a.toolListBarTo(y)
		return
	}
	if h.ID == "t:film" {
		a.drag = "tfilm"
		pSetCapture.Call(a.hwnd)
		a.toolScrubTo(x)
		return
	}
	if h.ID == "t:r:in" || h.ID == "t:r:out" {
		a.drag = h.ID
		pSetCapture.Call(a.hwnd)
		a.toolRangeDragTo(h.ID, x)
		return
	}
	if h.ID == "range:in" || h.ID == "range:out" {
		a.drag = h.ID
		pSetCapture.Call(a.hwnd)
		a.rangeDragTo(h.ID, x)
		return
	}
	if h.ID == "range:track" {
		// 点空白轨道：就近抓一个柄，然后就能一路拖
		fin, fout := a.rangeFrac()
		cxIn := a.rangeTrack.Left + int32(float64(a.rangeTrack.w()-1)*fin)
		cxOut := a.rangeTrack.Left + int32(float64(a.rangeTrack.w()-1)*fout)
		id := "range:out"
		if iabs32(x-cxIn) <= iabs32(x-cxOut) {
			id = "range:in"
		}
		a.drag = id
		a.press = id
		pSetCapture.Call(a.hwnd)
		a.rangeDragTo(id, x)
		return
	}
	if h.ID == "timeline" {
		a.drag = "timeline"
		pSetCapture.Call(a.hwnd)
		a.scrubTo(x)
		return
	}
	if h.ID == "gridbar" {
		a.drag = "gridbar"
		pSetCapture.Call(a.hwnd)
		a.scrollGridBar(y)
		return
	}
	if h.ID == "input" {
		a.focus = "input"
		pSetFocus.Call(a.hwnd)
		pInvalidateRect.Call(a.hwnd, 0, 0)
		return
	}
	a.focus = ""
	a.click(h.ID)
}

func (a *App) onMouseUp(x, y int32) {
	a.press = ""
	if a.drag == "tslider" || a.drag == "homebar" || a.drag == "tlistbar" {
		a.drag = ""
		pReleaseCapture.Call(a.hwnd)
		return
	}
	if a.drag == "tfilm" || a.drag == "t:r:in" || a.drag == "t:r:out" {
		a.drag = ""
		pReleaseCapture.Call(a.hwnd)
		if st := a.ts; st != nil {
			a.toolPreviewFlush(st)
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
		return
	}
	if a.drag == "range:in" || a.drag == "range:out" {
		a.drag = ""
		pReleaseCapture.Call(a.hwnd)
		// 松手再解一张真帧，拖的时候先用拼图格顶着
		a.pending = false
		a.wantT = a.curAt
		a.curSeq++
		req := frameReq{seq: a.curSeq, t: a.wantT, path: a.path, maxW: 1280, format: "jpg"}
		select {
		case a.reqCh <- req:
		default:
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
		return
	}
	if a.drag == "timeline" {
		a.drag = ""
		pReleaseCapture.Call(a.hwnd)
		a.pending = false
		a.wantT = a.curAt
		a.curSeq++
		req := frameReq{seq: a.curSeq, t: a.wantT, path: a.path, maxW: 1280, format: "jpg"}
		select {
		case a.reqCh <- req:
		default:
		}
		return
	}
	if a.drag == "gridbar" {
		a.drag = ""
		pReleaseCapture.Call(a.hwnd)
	}
}

func (a *App) onDblClick(x, y int32) {
	h := a.hitAt(x, y)
	if h == nil {
		return
	}
	switch h.ID {
	case "range:in":
		a.rangeIn = 0
		a.showToast("区间起点已清除")
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case "range:out":
		a.rangeOut = 0
		a.showToast("区间终点已清除")
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case "t:r:in":
		if st := a.ts; st != nil && st.preview != nil && !st.running {
			st.texts["ta"] = ""
			st.done, st.errMsg = false, ""
			a.showToast("起点已清除，从开头算")
			pInvalidateRect.Call(a.hwnd, 0, 0)
		}
	case "t:r:out":
		if st := a.ts; st != nil && st.preview != nil && !st.running {
			st.texts["tb"] = ""
			st.done, st.errMsg = false, ""
			a.showToast("终点已清除，到结尾算")
			pInvalidateRect.Call(a.hwnd, 0, 0)
		}
	}
}

// rangeDragTo 把鼠标位置换成时间：两头互相顶，谁被顶到谁跟着走
func (a *App) rangeDragTo(id string, x int32) {
	tr := a.rangeTrack
	dur := a.info.Duration
	if tr.w() <= 1 || dur <= 0 {
		return
	}
	f := float64(x-tr.Left) / float64(tr.w()-1)
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	t := f * dur
	step := 1.0 / a.info.FPS
	if a.info.FPS <= 0 || step <= 0 || step > 1 {
		step = 0.04
	}
	if id == "range:in" {
		if a.rangeOut > 0 && t > a.rangeOut-step {
			no := t + step
			if no > dur {
				no = dur
				t = dur - step
			}
			if t < 0 {
				t = 0
				no = step
			}
			a.rangeOut = no
		}
		a.rangeIn = t
	} else {
		if a.rangeIn > 0 && t < a.rangeIn+step {
			ni := t - step
			if ni < 0 {
				ni = 0
				t = step
			}
			a.rangeIn = ni
		}
		a.rangeOut = t
	}
	// 画面跟着柄走
	a.curAt = t
	a.wantT = t
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func iabs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

func (a *App) onWheel(x, y, delta int32) {
	if a.view == "home" {
		a.homeScroll -= delta * 64
		if a.homeScroll < 0 {
			a.homeScroll = 0
		}
		if a.homeScroll > a.homeMax {
			a.homeScroll = a.homeMax
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
		return
	}
	if a.view == "tool" {
		a.toolListScroll(y, delta)
		return
	}
	L := a.layout()
	// 结果网格里滚缩略图
	if L.resultGrid.in(x, y+a.scroll) {
		// 滚轮向前（delta>0）＝ 往上翻，跟浏览器/资源管理器一致
		a.gridScroll -= delta * 60
		if a.gridScroll < 0 {
			a.gridScroll = 0
		}
		if a.gridMax > 0 && a.gridScroll > a.gridMax {
			a.gridScroll = a.gridMax
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
		return
	}
	// 只有小窗口堆叠、整页放不下时才滚页面；双栏模式 scrollMax 恒为 0
	if a.scrollMax > 0 {
		a.scroll -= delta * 60
		if a.scroll < 0 {
			a.scroll = 0
		}
		if a.scroll > a.scrollMax {
			a.scroll = a.scrollMax
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
	}
}

func (a *App) scrollGridBar(y int32) {
	L := a.layout()
	gv := L.resultGrid
	y += a.scroll
	if gv.h() <= 0 || a.gridMax <= 0 {
		return
	}
	f := float64(y-gv.Top) / float64(gv.h())
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	a.gridScroll = int32(f * float64(a.gridMax))
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

// scrubTo 拖动时间轴：先用缩略图带的格子顶上，零延迟
func (a *App) scrubTo(x int32) {
	L := a.layout()
	tl := a.timelineRect(L)
	if tl.w() <= 12 || a.info.Duration <= 0 {
		return
	}
	f := float64(x-(tl.Left+20)) / float64(tl.w()-40)
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	a.curAt = f * a.info.Duration
	a.wantT = a.curAt
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func (a *App) timelineRect(L *layout) rect {
	return L.timeline
}

/* ---------------- 键盘 ---------------- */

func (a *App) onKey(vk int32) {
	if k := a.toolFocusKey(); k != "" {
		switch vk {
		case vkBack:
			if st := a.ts; st != nil {
				r := []rune(st.texts[k])
				if len(r) > 0 {
					st.texts[k] = string(r[:len(r)-1])
					st.done = false
					st.errMsg = ""
				}
				pInvalidateRect.Call(a.hwnd, 0, 0)
			}
			return
		case vkEsc, vkReturn:
			a.focus = ""
			pInvalidateRect.Call(a.hwnd, 0, 0)
			return
		case 0x56: // Ctrl+V：把剪贴板文字按当前字段规则粘进来
			// 数字字段里直接收到 V 也当粘贴处理（兼容不更新修饰键状态的键盘注入方式）
			if ctrlDown() || a.toolTextNumeric(k) {
				if txt := clipboardText(); txt != "" {
					a.toolTextAdd(k, txt)
				}
				return
			}
		}
		return
	}
	if a.focus == "input" {
		switch vk {
		case vkBack:
			s := a.inputText()
			if len(s) > 0 {
				r := []rune(s)
				a.setInputText(string(r[:len(r)-1]))
			}
			pInvalidateRect.Call(a.hwnd, 0, 0)
			return
		case vkEsc:
			a.focus = ""
			pInvalidateRect.Call(a.hwnd, 0, 0)
			return
		}
		return
	}
	if vk == vkEsc {
		if a.view == "tool" || a.view == "" {
			a.goHome()
		}
		return
	}
	if a.view == "tool" {
		a.onToolPreviewKey(vk)
		return
	}
	if a.view != "" {
		return
	}
	if !a.ready {
		return
	}
	step := 1.0 / a.info.FPS
	if shiftDown() {
		step = 1.0
	}
	switch vk {
	case vkLeft:
		a.seek(a.curAt - step)
	case vkRight:
		a.seek(a.curAt + step)
	case vkHome:
		a.seek(0)
	case vkEnd:
		a.seek(a.info.Duration - step)
	case vkC:
		a.captureFrame()
	case 0x49: // I 键：区间起点取当前画面
		a.rangeIn = a.curAt
		if a.rangeOut > 0 && a.rangeOut <= a.rangeIn {
			a.rangeOut = 0
		}
		a.showToast(fmt.Sprintf("起点 IN = %s", fmtTime(a.rangeIn)))
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case 0x4F: // O 键：区间终点取当前画面
		a.rangeOut = a.curAt
		if a.rangeOut <= a.rangeIn {
			a.rangeIn = 0
		}
		a.showToast(fmt.Sprintf("终点 OUT = %s", fmtTime(a.rangeOut)))
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case vkDel:
		if len(a.frames) > 0 {
			a.deleteSelected()
		}
	}
}

func (a *App) onChar(r rune) {
	if k := a.toolFocusKey(); k != "" {
		a.toolChar(k, r)
		return
	}
	if a.focus != "input" {
		return
	}
	if r < 32 || r == 127 {
		return
	}
	s := a.inputText()
	if len(s) >= 40 {
		return
	}
	a.setInputText(s + string(r))
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

/* ---------------- 点击分发 ---------------- */

func (a *App) click(id string) {
	switch {
	case id == "gohome":
		a.goHome()
	case strings.HasPrefix(id, "cat:"):
		a.cat = id[4:]
		a.homeScroll = 0
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case strings.HasPrefix(id, "tool:"):
		a.openTool(id[5:])
	case strings.HasPrefix(id, "t:"):
		a.toolClick(id)
	case id == "pick":
		a.pickVideo(false)
	case id == "repick":
		a.pickVideo(false)
	case id == "dropzone":
		a.pickVideo(false)
	case id == "theme":
		currentThemeMode = cycleThemeMode(currentThemeMode)
		a.saveThemeMode()
		a.applyThemeRuntime(true)
		a.showToast(themeLabel(currentThemeMode))
	case strings.HasPrefix(id, "nav:"):
		a.nav(id[4:])
	case id == "jumpfirst":
		a.seek(0)
	case id == "jumplast":
		a.seek(a.info.Duration - 1.0/a.info.FPS)
	case id == "capture":
		a.captureFrame()
	case strings.HasPrefix(id, "mode:"):
		a.mode = id[5:]
		a.focus = ""
		if a.mode == "key" {
			a.ensureKeyframes()
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case id == "range:in":
		if a.ready {
			a.rangeIn = a.curAt
			if a.rangeOut > 0 && a.rangeOut <= a.rangeIn {
				a.rangeOut = 0
			}
			a.showToast(fmt.Sprintf("起点 IN = %s", fmtTime(a.curAt)))
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case id == "range:out":
		if a.ready {
			a.rangeOut = a.curAt
			if a.rangeOut <= a.rangeIn {
				a.rangeIn = 0
			}
			a.showToast(fmt.Sprintf("终点 OUT = %s", fmtTime(a.curAt)))
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case id == "range:clear":
		a.rangeIn = 0
		a.rangeOut = 0
		a.showToast("区间已清空，回到全片")
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case strings.HasPrefix(id, "quick:"):
		a.modeVal = id[6:]
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case strings.HasPrefix(id, "fmt:"):
		a.format = id[4:]
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case strings.HasPrefix(id, "size:"):
		if v, err := strconv.Atoi(id[5:]); err == nil {
			a.sizeSel = v
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case strings.HasPrefix(id, "fps:"):
		if v, err := strconv.Atoi(id[4:]); err == nil {
			a.fpsSel = v
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case id == "batch":
		if a.busy == "batch" {
			a.cancelBatch()
		} else {
			a.startBatch()
		}
	case id == "tab:frames":
		a.tab = "frames"
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case id == "tab:queue":
		a.tab = "queue"
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case id == "selall":
		for _, f := range a.frames {
			f.Sel = true
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case id == "selnone":
		for _, f := range a.frames {
			f.Sel = false
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case id == "clearall":
		if len(a.frames) == 0 {
			return
		}
		if askYesNo("清空全部", "要清空所有已截取的帧吗？清空后不能恢复。") {
			for _, f := range a.frames {
				f.free()
			}
			a.frames = nil
			a.gridScroll = 0
			pInvalidateRect.Call(a.hwnd, 0, 0)
		}
	case id == "zip":
		a.exportZip()
	case id == "folder":
		a.exportFolder()
	case id == "qadd":
		a.pickVideo(true)
	case id == "qclear":
		a.queue = nil
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case id == "qrun":
		a.runQueue()
	case id == "ver":
		a.showAbout()
	case strings.HasPrefix(id, "ov:"):
		if a.info.Duration > 0 && a.ovN > 0 {
			if k, err := strconv.Atoi(id[3:]); err == nil {
				a.seek(a.info.Duration * (float64(k) + 0.5) / float64(a.ovN))
			}
		}
	case strings.HasPrefix(id, "frame:"):
		a.frameAction(id)
	}
}

func (a *App) nav(k string) {
	step := 1.0 / a.info.FPS
	switch k {
	case "first":
		a.seek(0)
	case "last":
		a.seek(a.info.Duration - step)
	case "prevframe":
		a.seek(a.curAt - step)
	case "nextframe":
		a.seek(a.curAt + step)
	case "prevsec":
		a.seek(a.curAt - 1)
	case "nextsec":
		a.seek(a.curAt + 1)
	}
}

func (a *App) seek(t float64) {
	if !a.ready {
		return
	}
	if t < 0 {
		t = 0
	}
	if t > a.info.Duration-0.001 {
		t = a.info.Duration - 0.001
	}
	if t < 0 {
		t = 0
	}
	a.curAt = t
	a.wantT = t
	a.pending = false
	a.curSeq++
	req := frameReq{seq: a.curSeq, t: t, path: a.path, maxW: 1280, format: "jpg"}
	select {
	case a.reqCh <- req:
	default:
	}
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func (a *App) frameAction(id string) {
	parts := strings.Split(id, "#")
	if len(parts) < 2 {
		return
	}
	idx, err := strconv.Atoi(strings.TrimPrefix(parts[0], "frame:"))
	if err != nil || idx < 0 || idx >= len(a.frames) {
		return
	}
	f := a.frames[idx]
	switch parts[1] {
	case "sel", "i":
		f.Sel = !f.Sel
	case "dl":
		a.saveOne(f)
	case "del":
		f.free()
		a.frames = append(a.frames[:idx], a.frames[idx+1:]...)
	}
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func nowMs() int64 { return time.Now().UnixNano() / 1e6 }
