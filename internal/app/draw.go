//go:build windows

package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

// paint 双缓冲绘制整个界面
func (a *App) paint() {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer pEndPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))

	if a.W <= 0 || a.H <= 0 {
		return
	}
	if a.buf == nil || a.buf.W != a.W || a.buf.H != a.H {
		if a.buf != nil {
			a.buf.free()
		}
		a.buf = newBitmap(a.W, a.H)
	}
	if a.buf == nil {
		return
	}
	if a.gfx == nil || a.gfx.scale != a.scale {
		a.gfx = newGfx(a.buf.dc, a.scale)
	} else {
		a.gfx.hdc = a.buf.dc
	}
	g := a.gfx
	a.draw(g)
	a.buf.blit(hdc, 0, 0, a.W, a.H)
}

func (a *App) draw(g *gfx) {
	// 命中区每帧重建；放在 draw 而不是 layout，避免输入路径调 layout 时把 hits 清空
	a.hits = a.hits[:0]
	a.hitOY = 0
	L := a.layout()
	// 绘制用快照，避免和后台取帧 goroutine 抢同一个 slice
	a.mu.Lock()
	if len(a.frames) > 0 {
		if cap(a.snap) < len(a.frames) {
			a.snap = make([]*Frame, len(a.frames))
		}
		a.snap = a.snap[:len(a.frames)]
		copy(a.snap, a.frames)
	} else {
		a.snap = a.snap[:0]
	}
	a.mu.Unlock()

	// 底色
	g.fill(0, 0, L.lw, L.lh, colBg)
	// 顶部一层很淡的青色柔光，模拟网页的径向渐变（要够淡，否则会出色带）
	for i := int32(0); i < 48; i++ {
		t := float64(i) / 48
		c := mix(colBg, 0x00eed322, 0.055*(1-t)*(1-t))
		g.fill(0, i*5, L.lw, 5, c)
	}

	g.oy = 0
	a.drawAppbar(g, L)
	if a.view == "home" {
		a.drawHome(g, L)
		a.drawToast(g, L)
		return
	}
	if a.view == "tool" {
		a.drawToolPage(g, L)
		a.drawToast(g, L)
		return
	}
	a.drawFeatures(g, L)

	// ---- 左侧（可滚动）----
	dcSave, _, _ := pSaveDC.Call(g.hdc)
	g.oy = -a.scroll
	a.hitOY = g.oy
	clipR := g.rc(padX-2, 98, L.lw-padX*2+4, L.lh-98)
	pIntersectClip.Call(g.hdc, uintptr(clipR.Left), uintptr(clipR.Top), uintptr(clipR.Right), uintptr(clipR.Bottom))
	a.drawVideoCard(g, L)
	a.drawOverview(g, L)
	a.drawResults(g, L)
	pRestoreDC.Call(g.hdc, dcSave)
	g.oy = 0
	a.hitOY = 0

	// ---- 右侧固定 ----
	a.drawPanel(g, L)

	a.drawToast(g, L)
}

/* ---------------- 顶栏 ---------------- */

func (a *App) drawAppbar(g *gfx, L *layout) {
	y := L.appbar.Top
	// logo 方块 26x26
	g.roundRect(padX, y+1, 26, 26, 8, colAccent, colAccent2, 1)
	// 中间画个"画框"符号
	g.rectLine(padX+7, y+8, 12, 12, colInk, 1)
	g.fill(padX+11, y+11, 4, 4, colInk)

	title, sub := "视频抽帧", "FRAMEGRAB"
	if a.view != "" {
		title, sub = "本地工具箱", "FRAMETOOLBOX"
	}
	g.text(title, padX+36, y, 130, 30, 16, 700, colText, 0)
	sx := padX + 36 + g.textW(title, 16, 700) + 10
	g.text(sub, sx, y+2, 130, 26, 11, 700, colMuted, 0)
	if a.view == "" {
		// 抽帧页也能回工具箱
		bx := sx + g.textW(sub, 11, 700) + 14
		br := rect{bx, y + 3, bx + 88, y + 31}
		a.addHit("gohome", br, 1)
		bg, bd := uint32(colSurface2), uint32(colLine)
		tc := uint32(0x00a28c7d)
		if a.hover == "gohome" {
			bd = colAccent
			tc = colAccent
		}
		bg, bd = a.tone("gohome", bg, bd)
		g.roundRect(br.Left, br.Top, br.w(), br.h(), 14, bg, bd, 1)
		g.text("← 工具箱", br.Left, br.Top, br.w(), br.h(), 11, 600, tc, 1)
	}

	// 右侧两个 pill
	label := "本地处理"
	w1 := g.textW(label, 11, 500) + 34
	ver := "v" + appVersion
	w2 := g.textW(ver, 11, 500) + 26
	x := L.lw - padX - w2
	verR := rect{x, y + 2, x + w2, y + 32}
	a.addHit("ver", verR, 0)
	g.roundRect(verR.Left, y+2, w2, 30, 15, colSurface2, colLine, 1)
	g.text(ver, verR.Left, y+2, w2, 30, 11, 500, colMuted, 1)

	x -= 8 + w1
	dotR := rect{x, y + 2, x + w1, y + 32}
	a.addHit("local", dotR, 0)
	g.roundRect(dotR.Left, y+2, w1, 30, 15, colSurface2, colLine, 1)
	g.circle(dotR.Left+13, y+17, 3, colGreen)
	g.text(label, dotR.Left+20, y+2, w1-24, 30, 11, 500, colMuted, 0)
}

func (a *App) drawFeatures(g *gfx, L *layout) {
	items := []string{"精准帧控制", "键盘快捷键", "本地安全处理", "ZIP批量导出", "无水印"}
	total := int32(0)
	ws := make([]int32, len(items))
	gap := int32(10)
	for i, s := range items {
		ws[i] = g.textW(s, 12, 500) + 34
		total += ws[i]
		if i > 0 {
			total += gap
		}
	}
	x := (L.lw - total) / 2
	y := L.feats.Top
	for i, s := range items {
		w := ws[i]
		g.roundRect(x, y, w, chipH, 14, colSurface2, colLine, 1)
		g.circle(x+14, y+chipH/2, 3, colAccent)
		g.text(s, x+22, y, w-26, chipH, 12, 500, 0x00d6c4b6, 0)
		x += w + gap
	}
}

/* ---------------- 视频卡 ---------------- */

func (a *App) drawVideoCard(g *gfx, L *layout) {
	v := L.video
	g.roundRect(v.Left, v.Top, v.w(), v.h(), cardRad, colSurface, colLine, 1)

	if !a.ready {
		dz := rect{v.Left + 18, v.Top + 18, v.Right - 18, v.Bottom - 18}
		a.addHit("dropzone", dz, 1)
		if a.hover == "dropzone" {
			g.roundRect(dz.Left, dz.Top, dz.w(), dz.h(), 16, 0x001a1810, colAccent, 2)
		} else {
			g.roundRect(dz.Left, dz.Top, dz.w(), dz.h(), 16, colSurface, 0x004a3324, 2)
		}
		cx := dz.Left + dz.w()/2
		cy := dz.Top + dz.h()/2

		// 图标框 70x70
		g.roundRect(cx-35, cy-118, 70, 70, 18, colSurface2, colLine, 1)
		// 播放三角
		g.fill(cx-8, cy-98, 3, 22, 0x00f5e76e)
		g.fill(cx-5, cy-102, 3, 30, 0x00f5e76e)
		g.fill(cx-2, cy-106, 3, 38, 0x00f5e76e)
		g.fill(cx+1, cy-102, 3, 30, 0x00f5e76e)
		g.fill(cx+4, cy-98, 3, 22, 0x00f5e76e)

		g.text("点击或拖拽视频到此处", dz.Left, cy-30, dz.w(), 34, 20, 700, colText, 1)
		g.text("MP4 / MKV / AVI / HEVC / ProRes 都走内置 ffmpeg，不用装解码器",
			dz.Left, cy+8, dz.w(), 22, 13, 500, colMuted, 1)

		btn := rect{cx - 76, cy + 44, cx + 76, cy + 44 + 42}
		a.addHit("pick", btn, 1)
		g.roundRect(btn.Left, btn.Top, btn.w(), btn.h(), btnRad, colAccent, 0, 0)
		g.text("选择视频", btn.Left, btn.Top, btn.w(), btn.h(), 14, 700, colInk, 1)
		return
	}

	// 顶条：名字一行、参数一行，右侧更换文件
	tb := L.topbar
	g.fill(tb.Left+1, tb.Top+1, tb.w()-2, tb.h()-1, colSurface2)
	g.text("⟳", tb.Left+18, tb.Top, 18, tb.h(), 14, 700, colAccent, 0)

	rp := rect{tb.Right - 18 - 104, tb.Top + 8, tb.Right - 18, tb.Top + 36}
	a.addHit("repick", rp, 1)
	rpbg := uint32(0x002f2118)
	rpbd := uint32(0x004a3324)
	if a.hover == "repick" || a.press == "repick" {
		rpbg = uint32(0x003a2a1e)
		rpbd = uint32(colAccent)
	}
	rpbg, _ = a.tone("repick", rpbg, rpbd)
	g.roundRect(rp.Left, rp.Top, rp.w(), rp.h(), 8, rpbg, rpbd, 1)
	g.text("⇄", rp.Left+11, rp.Top, 16, rp.h(), 13, 700, colAccent, 0)
	g.text("更换文件", rp.Left+29, rp.Top, rp.w()-34, rp.h(), 12, 700, colAccent, 0)

	nw := rp.Left - 12 - (tb.Left + 40)
	if nw < 60 {
		nw = 60
	}
	g.text(a.name, tb.Left+40, tb.Top+4, nw, 18, 13, 700, 0x00f5e7db, 0)
	meta := fmt.Sprintf("%d×%d · %.1f fps · %s", a.info.Width, a.info.Height, a.info.FPS, fmtTime(a.info.Duration))
	g.text(meta, tb.Left+40, tb.Top+23, nw, 16, 11, 500, colMuted, 0)

	// 舞台
	a.drawStage(g, L.stage)

	// 时间轴
	a.drawTimeline(g, L.timeline)

	// 控制台
	a.drawControls(g, L.ctrl)
}

// fitRect 把 srcW×srcH 等比放进 box 并居中
func fitRect(box rect, srcW, srcH int32) rect {
	if srcW <= 0 || srcH <= 0 {
		return box
	}
	sc := float64(box.w()) / float64(srcW)
	if float64(srcH)*sc > float64(box.h()) {
		sc = float64(box.h()) / float64(srcH)
	}
	dw := int32(float64(srcW)*sc + 0.5)
	dh := int32(float64(srcH)*sc + 0.5)
	dx := box.Left + (box.w()-dw)/2
	dy := box.Top + (box.h()-dh)/2
	return rect{dx, dy, dx + dw, dy + dh}
}

func (a *App) drawStage(g *gfx, st rect) {
	// 拖时间轴、拖区间柄时都用缩略图拼图顶上，零延迟
	if (a.drag == "timeline" || a.drag == "range:in" || a.drag == "range:out") &&
		a.info.Duration > 0 && a.sheetOK && a.sheet != nil {
		dst := fitRect(st, a.sheet.W/10, a.sheet.H/6)
		g.fill(dst.Left, dst.Top, dst.w(), dst.h(), colBlack)
		if a.drawSheetCell(g, dst, a.curAt) {
			a.stageBadge(g, st)
			return
		}
	}
	pic := a.curBmp
	if pic == nil {
		g.text("正在取画面…", st.Left, st.Top, st.w(), st.h(), 13, 500, colMuted, 1)
		return
	}
	// 黑底只铺画面本身的范围，竖屏素材两侧不会拖出两条黑边
	dst := fitRect(st, pic.W, pic.H)
	g.fill(dst.Left, dst.Top, dst.w(), dst.h(), colBlack)
	pic.blit(g.hdc, g.px(dst.Left), g.px(dst.Top), g.px(dst.w()), g.px(dst.h()))

	a.stageBadge(g, st)
}

func (a *App) stageBadge(g *gfx, st rect) {
	label := fmtTime(a.curAt) + "  ·  第 " + fmtNum(int(a.curAt*a.info.FPS)+1) + " 帧"
	tw := g.textW(label, 12, 500) + 24
	px := st.Left + 16
	py := st.Bottom - 16 - 26
	g.roundRect(px, py, tw, 26, 13, 0x001a0f08, 0x001a1410, 1)
	g.text(label, px, py, tw, 26, 12, 500, 0x00fbf6d7, 1)
}

/* ---------------- 时间轴 ---------------- */

func (a *App) drawTimeline(g *gfx, tl rect) {
	trackY := tl.Top + 19
	trackX := tl.Left + 20
	trackW := tl.w() - 40
	track := rect{trackX, trackY, trackX + trackW, trackY + 6}

	a.addHit("timeline", rect{trackX - 6, trackY - 12, trackX + trackW + 6, trackY + 18}, 1)

	g.roundRect(track.Left, track.Top, trackW, 6, 3, 0x0034201a, 0, 0)

	frac := float64(0)
	if a.info.Duration > 0 {
		frac = a.curAt / a.info.Duration
	}
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	pw := int32(float64(trackW) * frac)
	if pw > 0 {
		g.roundRect(track.Left, track.Top, pw, 6, 3, colAccent2, 0, 0)
		g.roundRect(track.Left+max32(0, pw-40), track.Top, min32(pw, 40), 6, 3, colAccent, 0, 0)
	}
	// 已截取的帧打点
	for _, f := range a.frames {
		if a.info.Duration <= 0 {
			continue
		}
		d := int32(float64(trackW) * (f.Time / a.info.Duration))
		if d < 0 || d > trackW {
			continue
		}
		g.circle(track.Left+d, track.Top+3, 3, colAccent)
	}
	// 手柄
	hx := track.Left + int32(float64(trackW)*frac)
	g.circle(hx, track.Top+3, 7, colWhite)
	g.circle(hx, track.Top+3, 4, colAccent)
}

/* ---------------- 控制条 ---------------- */

func (a *App) drawControls(g *gfx, ct rect) {
	g.hline(ct.Left+1, ct.Top, ct.w()-2, colLine)

	rowY := ct.Top + 14
	bw := int32(46)
	dispW := int32(150)
	gap := int32(10)
	if ct.w() < 620 {
		// 双栏预览卡比较窄，换紧凑一套，别把按钮顶到卡片边
		bw, dispW, gap = 42, 136, 8
	}
	bh := int32(38)

	center := ct.Left + ct.w()/2

	// 卡片太窄时去掉首尾两个跳转键（下面那排「第一帧/最后一帧」还在，不丢功能）
	left := []struct{ id, label string }{
		{"first", "|◀"},
		{"prevsec", "1s ◀"},
		{"prevframe", "◀ 1f"},
	}
	right := []struct{ id, label string }{
		{"nextframe", "1f ▶"},
		{"nextsec", "1s ▶"},
		{"last", "▶|"},
	}
	if ct.w() < 520 {
		left = left[1:]
		right = right[:2]
	}

	// 左侧
	nb := int32(len(left))
	x := center - dispW/2 - gap - (nb*(bw+6) + (nb-1)*gap)
	for _, b := range left {
		r := rect{x, rowY, x + bw + 6, rowY + bh}
		a.addHit("nav:"+b.id, r, 1)
		bg := uint32(colBtnBg)
		tc := uint32(0x00c8b6a8)
		if a.hover == "nav:"+b.id {
			bg = uint32(0x002e2116)
			tc = colAccent
		}
		if a.press == "nav:"+b.id {
			tc = colAccent
		}
		bg, _ = a.tone("nav:"+b.id, bg, colLine)
		g.roundRect(r.Left, r.Top, r.w(), r.h(), 10, bg, colLine, 1)
		g.text(b.label, r.Left, r.Top, r.w(), r.h(), 12, 700, tc, 1)
		x += bw + 6 + gap
	}

	// 中间时间
	tx := center - dispW/2
	g.text(fmtTime(a.curAt), tx, rowY - 2, dispW, 24, 19, 700, colWhite, 1)
	cnt := fmt.Sprintf("第 %s / %s 帧", fmtNum(int(a.curAt*a.info.FPS)+1), fmtNum(int(a.info.Duration*a.info.FPS)))
	g.text(cnt, tx, rowY + 20, dispW, 16, 11, 500, colMuted, 1)

	// 右侧
	x = center + dispW/2 + gap
	for _, b := range right {
		r := rect{x, rowY, x + bw + 6, rowY + bh}
		a.addHit("nav:"+b.id, r, 1)
		bg := uint32(colBtnBg)
		tc := uint32(0x00c8b6a8)
		if a.hover == "nav:"+b.id {
			bg = uint32(0x002e2116)
			tc = colAccent
		}
		if a.press == "nav:"+b.id {
			tc = colAccent
		}
		bg, _ = a.tone("nav:"+b.id, bg, colLine)
		g.roundRect(r.Left, r.Top, r.w(), r.h(), 10, bg, colLine, 1)
		g.text(b.label, r.Left, r.Top, r.w(), r.h(), 12, 700, tc, 1)
		x += bw + 6 + gap
	}

	// 第二行三个大按钮
	ay := rowY + bh + 14
	aw := (ct.w() - 40 - 20) / 3
	b1 := rect{ct.Left + 20, ay, ct.Left + 20 + aw, ay + 46}
	a.addHit("jumpfirst", b1, 1)
	bg1, bd1 := a.tone("jumpfirst", uint32(colBtnBg), uint32(colLine))
	g.roundRect(b1.Left, b1.Top, b1.w(), b1.h(), btnRad, bg1, bd1, 1)
	g.text("第一帧", b1.Left, b1.Top, b1.w(), b1.h(), 14, 600, 0x00e3d3c7, 1)

	b2 := rect{b1.Right + 10, ay, b1.Right + 10 + aw, ay + 46}
	a.addHit("capture", b2, 1)
	bg2, bd2 := a.tone("capture", uint32(colAccent), uint32(colAccent))
	g.roundRect(b2.Left, b2.Top, b2.w(), b2.h(), btnRad, bg2, bd2, 1)
	g.text("截取此帧", b2.Left, b2.Top, b2.w(), b2.h(), 14, 700, colInk, 1)

	b3 := rect{b2.Right + 10, ay, b2.Right + 10 + aw, ay + 46}
	a.addHit("jumplast", b3, 1)
	bg3, bd3 := a.tone("jumplast", uint32(colBtnBg), uint32(colLine))
	g.roundRect(b3.Left, b3.Top, b3.w(), b3.h(), btnRad, bg3, bd3, 1)
	g.text("最后一帧", b3.Left, b3.Top, b3.w(), b3.h(), 14, 600, 0x00e3d3c7, 1)

	// 快捷键提示
	hy := ay + 46 + 12
	if ct.w() < 470 {
		// 预览卡太窄，这一行挤不下，干脆不画
		return
	}
	hints := []string{"← / → 一帧", "Shift + ← / → 一秒", "Home / End 首尾", "C 截取"}
	total := int32(0)
	ws := make([]int32, len(hints))
	for i, h := range hints {
		ws[i] = g.textW(h, 11, 500) + 14
		total += ws[i]
		if i > 0 {
			total += 18
		}
	}
	if total > ct.w()-40 {
		total = 0
		for i, h := range hints {
			ws[i] = g.textW(h, 11, 500) + 8
			total += ws[i]
			if i > 0 {
				total += 10
			}
		}
		hx := ct.Left + (ct.w()-total)/2
		for i, h := range hints {
			g.text(h, hx, hy, ws[i], 18, 11, 500, colHint, 1)
			hx += ws[i] + 10
		}
		return
	}
	hx := ct.Left + (ct.w()-total)/2
	for i, h := range hints {
		g.text(h, hx, hy, ws[i], 18, 11, 500, colHint, 1)
		hx += ws[i] + 18
	}
}

/* ---------------- 全片概览 ---------------- */

// drawOverview 左下的缩略图带：整片按 8/12 段均匀取格，点一下跳过去
func (a *App) drawOverview(g *gfx, L *layout) {
	o := L.overview
	if o.w() <= 0 || o.h() <= 60 {
		return
	}
	g.roundRect(o.Left, o.Top, o.w(), o.h(), cardRad, colSurface, colLine, 1)

	x0 := o.Left + gridPad
	w := o.w() - gridPad*2
	g.fill(x0, o.Top+17, 3, 13, colAccent)
	g.text("全片概览", x0+10, o.Top+14, w-140, 20, 13, 700, colText, 0)
	g.text("点击跳到该时间点", o.Right-gridPad-120, o.Top+14, 120, 20, 11, 500, colMuted, 2)

	gap := int32(8)
	cw := (w - gap*3) / 4
	ch := cw * 9 / 16
	if cw < 40 || ch < 30 {
		return
	}
	// 卡片高就多排一行，8 段 / 12 段自适应，别留一大片空
	bodyH := o.h() - 42 - 26
	rows := (bodyH + gap) / (ch + gap)
	if rows < 1 {
		rows = 1
	}
	if rows > 3 {
		rows = 3
	}
	n := rows * 4
	a.ovN = n
	gridW := cw*4 + gap*3
	gridH := rows*ch + (rows-1)*gap
	sx := x0 + (w-gridW)/2
	y0 := o.Top + 42
	// 卡片比内容高的时候把缩略图垂直居中，别全堆在上面
	if slack := bodyH - gridH; slack > 0 {
		y0 += slack / 2
	}

	nf := float64(n)
	cur := int32(-1)
	if a.info.Duration > 0 {
		cur = int32(a.curAt / a.info.Duration * nf)
		if cur >= n {
			cur = n - 1
		}
	}

	tcols, trows := int32(10), int32(6)
	cellW, cellH := int32(0), int32(0)
	if a.sheetOK && a.sheet != nil && a.sheet.W > 0 {
		cellW, cellH = a.sheet.W/tcols, a.sheet.H/trows
	}

	for i := int32(0); i < n; i++ {
		cx := sx + (i%4)*(cw+gap)
		cy := y0 + (i/4)*(ch+gap)
		id := fmt.Sprintf("ov:%d", i)
		a.addHit(id, rect{cx, cy, cx + cw, cy + ch}, 1)

		bord := uint32(colLine)
		if a.hover == id {
			bord = 0x006e5533
		}
		if i == cur {
			bord = colAccent
		}
		g.roundRect(cx, cy, cw, ch, 6, colCard, bord, 1)

		// 取格和时间标签走同一套映射：先算这一格的中心时间，再换成拼图里的格号，
		// 标签写的是格号对应的真实时间，所以图和时间永远对得上（以前各算各的，短片整段错位）
		target := a.info.Duration * (float64(i) + 0.5) / nf
		t := target
		var idx int32
		if cellW > 0 && a.sheetFPS > 0 {
			idx = int32(target*a.sheetFPS + 0.5)
			last := a.sheetN - 1
			if last < 0 || last > tcols*trows-1 {
				last = tcols*trows - 1
			}
			if idx > last {
				idx = last
			}
			if idx < 0 {
				idx = 0
			}
			t = float64(idx) / a.sheetFPS
			sxc := (idx % tcols) * cellW
			syc := (idx / tcols) * cellH
			g.fill(cx+2, cy+2, cw-4, ch-4, colBlack)
			a.sheet.blitPart(g.hdc, sxc, syc, cellW, cellH, g.px(cx+2), g.px(cy+2), g.px(cw-4), g.px(ch-4))
		} else {
			g.text("…", cx, cy, cw, ch, 12, 500, colHint, 1)
		}
		lab := fmtTime(t)
		lw := g.textW(lab, 10, 500) + 12
		ly := cy + ch - 20
		g.roundRect(cx+4, ly, lw, 16, 8, 0x00160d08, 0, 0)
		g.text(lab, cx+4, ly, lw, 16, 10, 500, 0x00d8c9bb, 1)
	}

	// 底部一行：有没有缩略图、覆盖了几段
	if o.h() >= 210 {
		note := "缩略图来自预解析缓存，换片会自动重建"
		c := uint32(colHint)
		if !a.sheetOK {
			note = "缩略图还没生成好，稍等几秒"
		}
		g.text(note, x0, o.Bottom-32, w, 18, 11, 500, c, 0)
	}
}

/* ---------------- toast ---------------- */

func (a *App) drawToast(g *gfx, L *layout) {
	if a.toast == "" {
		return
	}
	t := time.Since(a.toastAt)
	alpha := float64(1)
	if t < 150*time.Millisecond {
		alpha = float64(t) / float64(150*time.Millisecond)
	}
	if t > 2200*time.Millisecond {
		alpha = 1 - float64(t-2200*time.Millisecond)/float64(300*time.Millisecond)
	}
	if alpha <= 0 {
		return
	}
	w := g.textW(a.toast, 13, 500) + 44
	x := (L.lw - w) / 2
	y := L.lh - 66
	g.roundRect(x, y, w, 40, 20, 0x00211710, 0x00473325, 1)
	g.text(a.toast, x, y, w, 40, 13, 500, colText, 1)
}

func (a *App) showToast(s string) {
	a.toast = s
	a.toastAt = time.Now()
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

/* ---------------- 小工具 ---------------- */

func fmtTime(t float64) string {
	if t < 0 {
		t = 0
	}
	m := int(t) / 60
	s := t - float64(m*60)
	return fmt.Sprintf("%d:%06.3f", m, s)
}

func fmtNum(n int) string {
	if n < 0 {
		n = 0
	}
	return fmt.Sprintf("%d", n)
}

func fileBase(p string) string {
	b := filepath.Base(p)
	return strings.TrimSuffix(b, filepath.Ext(b))
}

func (a *App) addHit(id string, r rect, cur int32) {
	// 绘制坐标带 g.oy（滚动偏移），命中区必须用同一偏移，否则滚动后按钮点不中
	if a.hitOY != 0 {
		r.Top += a.hitOY
		r.Bottom += a.hitOY
	}
	// 网格里的卡片滚出视口后仍会算命中区，必须裁掉，否则会盖到上面的按钮
	if a.hitClipOn {
		r = r.intersect(a.hitClip)
		if r.w() <= 0 || r.h() <= 0 {
			return
		}
	}
	a.hits = append(a.hits, hit{ID: id, R: r, Cur: cur})
}

func (a *App) hitAt(x, y int32) *hit {
	for i := len(a.hits) - 1; i >= 0; i-- {
		if a.hits[i].R.in(x, y) {
			return &a.hits[i]
		}
	}
	return nil
}
