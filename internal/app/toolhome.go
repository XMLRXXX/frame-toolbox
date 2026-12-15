//go:build windows

package app

import (
	"fmt"
)

/* ---------------- 工具箱首页 ---------------- */

// drawHomeCats 分类胶囊（复用 L.feats 这一行）
func (a *App) drawHomeCats(g *gfx, L *layout) {
	x := L.feats.Left
	y := L.feats.Top
	for _, c := range toolCats {
		if c.key != "all" && toolCountInCat(c.key) == 0 {
			continue
		}
		label := fmt.Sprintf("%s %02d", c.label, toolCountInCat(c.key))
		w := g.textW(label, 12, 500) + 30
		a.chip(g, "cat:"+c.key, label, x, y, w, a.cat == c.key)
		x += w + 8
	}
}

func (a *App) drawHome(g *gfx, L *layout) {
	g.oy = 0
	a.hitOY = 0
	a.drawHomeCats(g, L)

	top := int32(100)
	bottom := L.lh - 10
	gap := int32(16)
	cols := int32(4)
	cw := (L.lw - 2*padX - gap*(cols-1)) / cols
	ch := int32(150)

	cats := []string{"video", "audio", "image", "doc"}
	if a.cat != "all" {
		cats = []string{a.cat}
	}
	// 先算总高度做滚动范围
	totalH := int32(0)
	for _, c := range cats {
		defs := toolsInCat(c)
		if len(defs) == 0 {
			continue
		}
		rows := (int32(len(defs)) + cols - 1) / cols
		totalH += 36 + rows*(ch+gap) + 8
	}
	viewH := bottom - top
	a.homeMax = totalH + 8 - viewH
	if a.homeMax < 0 {
		a.homeMax = 0
	}
	if a.homeScroll > a.homeMax {
		a.homeScroll = a.homeMax
	}
	if a.homeScroll < 0 {
		a.homeScroll = 0
	}

	dcSave, _, _ := pSaveDC.Call(g.hdc)
	clipR := g.rc(padX-4, top, L.lw-padX*2+8, viewH)
	pIntersectClip.Call(g.hdc, uintptr(clipR.Left), uintptr(clipR.Top), uintptr(clipR.Right), uintptr(clipR.Bottom))
	g.oy = -a.homeScroll
	a.hitOY = g.oy

	y := top + 6
	for _, c := range cats {
		defs := toolsInCat(c)
		if len(defs) == 0 {
			continue
		}
		// 分组标题：// 视频 ───────── 05
		label := catLabel(c)
		hx := int32(padX + 4)
		g.text("//", hx, y+2, 24, 20, 13, 700, colAccent, 0)
		g.text(label, hx+24, y+2, 120, 20, 13, 700, colText, 0)
		lx := hx + 24 + g.textW(label, 13, 700) + 12
		cnt := fmt.Sprintf("%02d", len(defs))
		cntW := g.textW(cnt, 11, 700)
		lineW := L.lw - padX - 4 - cntW - 12 - lx
		if lineW > 10 {
			g.hline(lx, y+12, lineW, colLine)
		}
		g.text(cnt, L.lw-padX-4-cntW-6, y+2, cntW+6, 20, 11, 700, colHint, 0)
		y += 36

		for i, d := range defs {
			col := int32(i) % cols
			row := int32(i) / cols
			cx := padX + col*(cw+gap)
			cy := y + row*(ch+gap)
			a.drawToolCard(g, d, cx, cy, cw, ch)
		}
		rows := (int32(len(defs)) + cols - 1) / cols
		y += rows*(ch+gap) + 8
	}
	pRestoreDC.Call(g.hdc, dcSave)
	g.oy = 0
	a.hitOY = 0

	// 右侧细滚动条
	if a.homeMax > 0 {
		barH := int32(float64(viewH) * float64(viewH) / float64(totalH+8))
		if barH < 36 {
			barH = 36
		}
		frac := float64(a.homeScroll) / float64(a.homeMax)
		barY := top + int32(frac*float64(viewH-barH))
		a.addHit("homebar", rect{L.lw - 14, barY, L.lw - 2, barY + barH}, 1)
		bc := uint32(0x003a2c20)
		if a.drag == "homebar" || a.hover == "homebar" {
			bc = 0x005c4630
		}
		g.roundRect(L.lw-10, barY, 6, barH, 3, bc, 0, 0)
	}
}

func (a *App) drawToolCard(g *gfx, d toolDef, x, y, cw, ch int32) {
	id := "tool:" + d.id
	a.addHit(id, rect{x, y, x + cw, y + ch}, 1)

	bg := uint32(colSurface)
	bord := uint32(colLine)
	if a.hover == id && a.press != id {
		bg = 0x00261a13
		bord = colAccent
	}
	bg, bord = a.tone(id, bg, bord)
	g.roundRect(x, y, cw, ch, 14, bg, bord, 1)

	dy := int32(0)
	if a.press == id {
		dy = 1
	}
	// 图标框
	bx, by := x+16, y+16+dy
	g.roundRect(bx, by, 36, 36, 10, colSurface2, colLine, 1)
	bsz := int32(15)
	if len(d.badge) >= 3 {
		bsz = 10
	} else if len(d.badge) == 2 {
		bsz = 12
	}
	g.text(d.badge, bx, by, 36, 36, bsz, 700, colAccent, 1)

	// 悬停时右上角箭头
	if a.hover == id {
		g.text("↗", x+cw-34, y+14+dy, 22, 22, 14, 700, colAccent, 1)
	}

	// 标题 + 说明
	g.text(d.title, bx+36+10, y+16+dy, cw-16-46-24, 24, 15, 700, colText, 0)
	g.textWrap(d.desc, x+16, y+62+dy, cw-32, 42, 12, 500, colMuted)

	// 底行等宽参数提示
	hy := y + ch - 32 + dy
	g.circle(x+21, hy+9, 3, colAccent)
	g.text(d.hint, x+30, hy, cw-46, 18, 10, 500, colHint, 0)
}

// homeScrollTo 拖首页滚动条
func (a *App) homeScrollTo(y int32) {
	L := a.layout()
	top := int32(100)
	viewH := L.lh - 10 - top
	if viewH <= 0 || a.homeMax <= 0 {
		return
	}
	f := float64(y-top) / float64(viewH)
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	a.homeScroll = int32(f * float64(a.homeMax))
	pInvalidateRect.Call(a.hwnd, 0, 0)
}