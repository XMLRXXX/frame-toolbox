//go:build windows

package app

// layout 负责把逻辑尺寸算成各块矩形，并把可点击区域塞进 hits。
type layout struct {
	lw, lh int32

	appbar rect
	feats  rect

	left  rect // 左栏整块
	right rect // 右栏卡片

	video    rect // 视频卡
	overview rect // 全片概览（双栏且放得下才有）
	results  rect // 结果卡

	topbar   rect
	stage    rect
	timeline rect
	ctrl     rect

	resultHead rect // 页签行
	resultActs rect // 操作按钮行
	resultGrid rect // 网格视口

	twoCol    bool
	contentH  int32
	scrollMax int32
}

func (a *App) lw() int32 { return int32(float64(a.W)/a.scale + 0.5) }
func (a *App) lh() int32 { return int32(float64(a.H)/a.scale + 0.5) }

func (a *App) layout() *layout {
	L := &layout{lw: a.lw(), lh: a.lh()}

	L.appbar = rect{padX, 10, L.lw - padX, 10 + appbarH}
	L.feats = rect{padX, 72, L.lw - padX, 72 + chipH}

	top := int32(84)
	bottom := L.lh - 12
	rightX := L.lw - padX - panelW
	leftW := rightX - gapMain - padX
	if leftW < 520 {
		leftW = 520
	}
	L.left = rect{padX, top, padX + leftW, bottom}
	L.right = rect{rightX, top, rightX + panelW, bottom}

	// 没载入视频时整块左栏就是拖放区，不摆结果卡
	if !a.ready {
		L.video = L.left
		L.contentH = bottom
		return L
	}

	availH := bottom - top
	// 双栏：左预览右网格。窗口不够宽就退回上下堆叠
	L.twoCol = leftW >= twoColMin
	vw := leftW
	if L.twoCol {
		vw = leftW * 545 / 1000
		// 结果栏至少 440，才放得下那排操作按钮
		if maxVw := leftW - gapMain - 440; vw > maxVw {
			vw = maxVw
		}
		if vw < 360 {
			vw = 360
		}
	}

	// 舞台高度跟素材比例走，16:9 正好铺满
	reserve := int32(0)
	if L.twoCol {
		reserve = 150 // 给概览卡留的高度
	} else {
		reserve = 250 + gapMain // 堆叠时给结果卡留的高度
	}
	natural := int32(float64(vw)*9/16 + 0.5)
	if a.info.Width > 0 && a.info.Height > 0 {
		natural = int32(float64(vw)*float64(a.info.Height)/float64(a.info.Width) + 0.5)
	}
	maxStage := availH - cardTopH - timelineH - ctrlH - reserve
	if maxStage < 170 {
		maxStage = 170
	}
	stageH := natural
	if stageH > maxStage {
		stageH = maxStage
	}
	if stageH < 170 {
		stageH = 170
	}
	videoH := cardTopH + stageH + timelineH + ctrlH

	if L.twoCol {
		L.video = rect{padX, top, padX + vw, top + videoH}
		L.results = rect{padX + vw + gapMain, top, padX + leftW, bottom}
		L.overview = rect{padX, top + videoH + gapMain, padX + vw, bottom}
		if L.overview.h() < 150 {
			L.overview = rect{}
		}
		L.contentH = bottom
	} else {
		L.video = rect{padX, top, padX + vw, top + videoH}
		resultH := bottom - (L.video.Bottom + gapMain)
		if resultH < 210 {
			resultH = 210
		}
		L.results = rect{padX, L.video.Bottom + gapMain, padX + leftW, L.video.Bottom + gapMain + resultH}
		L.contentH = L.results.Bottom + 24
		L.scrollMax = L.contentH - bottom
		if L.scrollMax < 0 {
			L.scrollMax = 0
		}
	}

	L.topbar = rect{L.video.Left, L.video.Top, L.video.Right, L.video.Top + cardTopH}
	L.stage = rect{L.video.Left, L.topbar.Bottom, L.video.Right, L.topbar.Bottom + stageH}
	L.timeline = rect{L.video.Left, L.stage.Bottom, L.video.Right, L.stage.Bottom + timelineH}
	L.ctrl = rect{L.video.Left, L.timeline.Bottom, L.video.Right, L.video.Bottom}

	r := L.results
	L.resultHead = rect{r.Left + gridPad, r.Top + 12, r.Right - gridPad, r.Top + 12 + 28}
	L.resultActs = rect{r.Left + gridPad, L.resultHead.Bottom + 8, r.Right - gridPad, L.resultHead.Bottom + 8 + 30}
	L.resultGrid = rect{r.Left + gridPad, L.resultActs.Bottom + 10, r.Right - gridPad, r.Bottom - 12}

	if a.scroll > L.scrollMax {
		a.scroll = L.scrollMax
	}
	if a.scroll < 0 {
		a.scroll = 0
	}
	return L
}
