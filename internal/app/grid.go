//go:build windows

package app

import (
	"fmt"
	"strconv"
)

const (
	cardInfoH = 32
	cardGap   = 14
	gridPad   = 22
	cardMinW  = 148 // 卡片最窄这么多，再窄就少排一列
)

// cardMetrics 按可用宽度算列数和卡片尺寸，窗口变宽就多排一列
func cardMetrics(w int32) (cw, ch, cols int32) {
	cols = (w + cardGap) / (cardMinW + cardGap)
	if cols < 2 {
		cols = 2
	}
	if cols > 8 {
		cols = 8
	}
	cw = (w+cardGap)/cols - cardGap
	ch = cw * 9 / 16
	if ch < 48 {
		ch = 48
	}
	return
}

func (a *App) drawResults(g *gfx, L *layout) {
	r := L.results
	if r.w() <= 40 || r.h() <= 40 {
		return
	}
	g.roundRect(r.Left, r.Top, r.w(), r.h(), cardRad, colSurface, colLine, 1)

	x0 := L.resultHead.Left
	w := L.resultHead.w()
	y := L.resultHead.Top

	// 页签
	t1 := fmt.Sprintf("你的帧 (%d)", len(a.snap))
	t2 := fmt.Sprintf("队列 (%d)", len(a.queue))
	tw1 := g.textW(t1, 14, 700) + 20
	tw2 := g.textW(t2, 14, 700) + 20
	a.addHit("tab:frames", rect{x0, y, x0 + tw1, y + 28}, 1)
	a.addHit("tab:queue", rect{x0 + tw1 + 12, y, x0 + tw1 + 12 + tw2, y + 28}, 1)

	c1 := uint32(colMuted)
	if a.tab == "frames" || a.tab == "" {
		c1 = colText
	}
	g.text(t1, x0, y, tw1, 28, 14, 700, c1, 0)
	if a.tab == "frames" || a.tab == "" {
		g.fill(x0, y+28, g.textW(t1, 14, 700), 2, colAccent)
	}
	c2 := uint32(colMuted)
	if a.tab == "queue" {
		c2 = colText
	}
	g.text(t2, x0+tw1+12, y, tw2, 28, 14, 700, c2, 0)
	if a.tab == "queue" {
		g.fill(x0+tw1+12, y+28, g.textW(t2, 14, 700), 2, colAccent)
	}

	// 第二行：操作按钮，从右往左排
	bh := L.resultActs.h()
	by := L.resultActs.Top
	acts := []struct{ id, label string }{}
	if a.tab == "queue" {
		acts = []struct{ id, label string }{
			{"qadd", "继续添加"}, {"qclear", "清空队列"}, {"qrun", "开始处理"},
		}
	} else {
		acts = []struct{ id, label string }{
			{"selall", "全选"}, {"selnone", "取消全选"}, {"clearall", "清空全部"}, {"folder", "导出到文件夹"}, {"zip", "下载选中 (ZIP)"},
		}
	}
	// 窄卡片里按钮会顶到边，字号缩一档
	fz := int32(12)
	if w < 380 {
		fz = 11
	}
	disabled := a.tab == "frames" && len(a.snap) == 0
	widths := make([]int32, len(acts))
	total := int32(0)
	for i, it := range acts {
		widths[i] = g.textW(it.label, fz, 600) + 16
		total += widths[i]
	}
	gapB := int32(8)
	if total+gapB*int32(len(acts)-1) > w {
		gapB = 4
	}

	bx := x0 + w
	for i := len(acts) - 1; i >= 0; i-- {
		bx -= widths[i]
		rr := rect{bx, by, bx + widths[i], by + bh}
		if !disabled {
			a.addHit(acts[i].id, rr, 1)
		}
		primary := acts[i].id == "folder" || acts[i].id == "qrun"
		danger := acts[i].id == "clearall"
		bg := uint32(colBtnBg)
		bord := uint32(colLine)
		tc := uint32(0x00d8c6b8)
		if disabled {
			tc = uint32(0x005a4e42)
		} else if primary {
			bg = colAccent
			bord = colAccent
			tc = colInk
		} else if danger {
			tc = 0x009b9bf1
			bord = 0x0029223a
		} else if a.hover == acts[i].id {
			bg = 0x002f2118
			tc = colText
		}
		if !disabled {
			bg, bord = a.tone(acts[i].id, bg, bord)
		}
		g.roundRect(rr.Left, rr.Top, rr.w(), rr.h(), 8, bg, bord, 1)
		g.text(acts[i].label, rr.Left, rr.Top, rr.w(), rr.h(), fz, 600, tc, 1)
		bx -= gapB
	}

	gd := L.resultGrid
	if a.tab == "queue" {
		a.drawQueue(g, gd.Left, gd.Top, gd.w(), gd.h())
		return
	}
	a.drawFrameGrid(g, gd.Left, gd.Top, gd.w(), gd.h())
}

func (a *App) drawFrameGrid(g *gfx, x0, y0, w, h int32) {
	if w <= 20 || h <= 20 {
		return
	}
	if len(a.snap) == 0 {
		g.text("还没有截取任何帧", x0, y0, w, h/2, 13, 500, 0x005c5045, 1)
		g.text("用「截取此帧」或右侧的「批量添加帧」开始", x0, y0+24, w, h/2, 12, 500, 0x004a4038, 1)
		a.gridMax = 0
		return
	}
	cw, ch, cols := cardMetrics(w)
	rowH := ch + cardInfoH + cardGap
	rows := (int32(len(a.snap)) + cols - 1) / cols
	contentH := rows*rowH - cardGap
	a.gridMax = contentH - h
	if a.gridMax < 0 {
		a.gridMax = 0
	}
	if a.gridScroll > a.gridMax {
		a.gridScroll = a.gridMax
	}
	if a.gridScroll < 0 {
		a.gridScroll = 0
	}

	dcSave, _, _ := pSaveDC.Call(g.hdc)
	cr := g.rc(x0-2, y0-2, w+4, h+4)
	pIntersectClip.Call(g.hdc, uintptr(cr.Left), uintptr(cr.Top), uintptr(cr.Right), uintptr(cr.Bottom))

	startRow := a.gridScroll / rowH
	endRow := (a.gridScroll + h) / rowH
	if startRow < 0 {
		startRow = 0
	}
	if endRow > rows-1 {
		endRow = rows - 1
	}

	a.hitClip = rect{x0, y0, x0 + w, y0 + h}
	a.hitClipOn = true
	for row := startRow; row <= endRow; row++ {
		for c := int32(0); c < cols; c++ {
			idx := int(row*cols + c)
			if idx >= len(a.snap) {
				break
			}
			f := a.snap[idx]
			cx := x0 + c*(cw+cardGap)
			cy := y0 + row*rowH - a.gridScroll
			a.drawFrameCard(g, f, idx, cx, cy, cw, ch)
		}
	}
	a.hitClipOn = false
	pRestoreDC.Call(g.hdc, dcSave)

	// 滚动条：6px 的细条，命中区放宽到 14px 才好抓
	if a.gridMax > 0 {
		barH := int32(float64(h) * float64(h) / float64(contentH))
		if barH < 30 {
			barH = 30
		}
		barY := y0 + int32(float64(h-a.gridScroll)*float64(h-a.gridScroll)/float64(contentH))
		if barY+barH > y0+h {
			barY = y0 + h - barH
		}
		a.addHit("gridbar", rect{x0 + w + 1, barY, x0 + w + 15, barY + barH}, 1)
		barCol := uint32(0x003a2c20)
		if a.drag == "gridbar" || a.hover == "gridbar" {
			barCol = 0x005c4630
		}
		g.roundRect(x0+w+4, barY, 6, barH, 3, barCol, 0, 0)
	}
}

func (a *App) drawFrameCard(g *gfx, f *Frame, idx int, x, y, cw, ch int32) {
	id := "frame:" + strconv.Itoa(idx)
	a.addHit(id+"#i", rect{x, y, x + cw, y + ch}, 1)
	a.addHit(id+"#sel", rect{x + 8, y + ch + 6, x + 30, y + ch + 28}, 1)
	a.addHit(id+"#dl", rect{x + cw - 68, y + ch + 6, x + cw - 44, y + ch + 28}, 1)
	a.addHit(id+"#del", rect{x + cw - 38, y + ch + 6, x + cw - 12, y + ch + 28}, 1)

	bord := uint32(colLine)
	if f.Sel {
		bord = uint32(colAccent)
	} else if a.hover == id+"#i" {
		bord = uint32(0x006e5533)
	}
	g.roundRect(x, y, cw, ch+cardInfoH, 12, colCard, bord, 1)

	// 图：缩略图缓存，同尺寸只缩一次；滚动时走 1:1 贴图，不再每帧拉伸大图
	if f.Img != nil {
		pic := f.Img
		sc := float64(cw-2) / float64(pic.W)
		if float64(pic.H)*sc > float64(ch) {
			sc = float64(ch) / float64(pic.H)
		}
		dw := int32(float64(pic.W) * sc)
		dh := int32(float64(pic.H) * sc)
		dx := x + (cw-dw)/2
		dy := y + (ch-dh)/2
		if f.Thumb == nil || f.ThumbW != dw || f.ThumbH != dh {
			if f.Thumb != nil {
				f.Thumb.free()
				f.Thumb = nil
			}
			if t := newBitmap(g.px(dw), g.px(dh)); t != nil {
				pic.blit(t.dc, 0, 0, t.W, t.H)
				f.Thumb, f.ThumbW, f.ThumbH = t, dw, dh
			}
		}
		if f.Thumb != nil {
			f.Thumb.blit1to1(g.hdc, g.px(dx), g.px(dy))
		}
	}

	// 悬停时右上角操作
	if a.hover == id+"#i" {
		btn1 := rect{x + cw - 34, y + 6, x + cw - 8, y + 32}
		g.roundRect(btn1.Left, btn1.Top, btn1.w(), btn1.h(), 7, 0x001e1208, colLine, 1)
		g.text("↓", btn1.Left, btn1.Top, btn1.w(), btn1.h(), 12, 700, colText, 1)
		btn2 := rect{x + 8, y + 6, x + 34, y + 32}
		g.roundRect(btn2.Left, btn2.Top, btn2.w(), btn2.h(), 7, 0x001e1208, colLine, 1)
		g.text("⤓", btn2.Left, btn2.Top, btn2.w(), btn2.h(), 12, 700, colText, 1)
	}

	// 勾选
	cbx := x + 10
	cby := y + ch + 8
	if f.Sel {
		g.roundRect(cbx, cby, 16, 16, 4, colAccent, 0, 0)
		g.text("✓", cbx, cby, 16, 16, 11, 700, colInk, 1)
	} else {
		g.roundRect(cbx, cby, 16, 16, 4, colCard, 0x00574739, 1)
	}

	// 帧号
	numTxt := "#" + strconv.Itoa(f.Num)
	nw := g.textW(numTxt, 11, 700) + 12
	g.roundRect(x+34, y+ch+9, nw, 16, 4, 0x002e2117, 0, 0)
	g.text(numTxt, x+34, y+ch+9, nw, 16, 11, 700, 0x00fff38f, 1)

	// 时间：卡片够宽才写，不然会跟帧号打架
	if cw >= 160 {
		g.text(fmtTime(f.Time), x+cw-78, y+ch+9, 66, 16, 10, 500, 0x0098806f, 2)
	}
}

func (a *App) drawQueue(g *gfx, x0, y0, w, h int32) {
	if len(a.queue) == 0 {
		g.text("队列是空的", x0, y0, w, h/2, 13, 500, 0x005c5045, 1)
		g.text("在选文件时多选几个视频，或者把多个视频拖进窗口", x0, y0+24, w, h/2, 12, 500, 0x004a4038, 1)
		return
	}
	y := y0
	for i, q := range a.queue {
		if y+52 > y0+h {
			break
		}
		id := "qrow:" + strconv.Itoa(i)
		a.addHit(id, rect{x0, y, x0 + w, y + 46}, 0)
		bord := uint32(colLine)
		if q.State == "run" {
			bord = 0x008c6a1a
		}
		g.roundRect(x0, y, w, 46, 10, colSurface2, bord, 1)
		g.text(q.Name, x0+14, y, w-190, 46, 13, 600, colText, 0)
		st := "等待"
		sc := uint32(colMuted)
		switch q.State {
		case "run":
			st = fmt.Sprintf("处理中 %d%%", q.Count)
			sc = uint32(colAccent)
		case "done":
			st = "已导出 " + strconv.Itoa(q.Count) + " 张"
			sc = uint32(colGreen)
		case "fail":
			st = "失败"
			sc = uint32(colDanger)
		}
		if q.Msg != "" && q.State != "done" {
			st = q.Msg
		}
		g.text(st, x0+w-176, y, 162, 46, 11, 500, sc, 2)
		y += 52
	}
}
