//go:build windows

package app

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"tinytools/frame-toolbox/internal/ffmpeg"
)

/* ---------------- 工具页布局 ---------------- */

type toolRects struct {
	back  rect
	left  rect
	right rect
	foot  rect
	body  rect // 左卡文件区
}

func (a *App) toolRects(L *layout) toolRects {
	var t toolRects
	t.back = rect{padX, 78, padX + 104, 78 + 30}
	rightW := int32(440)
	if L.lw < 1240 {
		rightW = 410
	}
	top := int32(118)
	bottom := L.lh - 12
	footH := int32(86)
	cardsBottom := bottom - footH - 12
	t.left = rect{padX, top, L.lw - padX - rightW - gapMain, cardsBottom}
	t.right = rect{L.lw - padX - rightW, top, L.lw - padX, cardsBottom}
	t.foot = rect{padX, cardsBottom + 12, L.lw - padX, bottom}
	t.body = rect{t.left.Left + 16, t.left.Top + 50, t.left.Right - 16, t.left.Bottom - 16}
	if t.body.h() < 80 {
		t.body.Top = t.left.Bottom - 16 - 80
	}
	return t
}

/* ---------------- 面包屑 / 标题行 ---------------- */

func (a *App) drawToolHead(g *gfx, L *layout, tr toolRects) {
	// 返回按钮
	r := tr.back
	bg := uint32(colSurface2)
	bord := uint32(colLine)
	tc := uint32(colMuted2)
	if a.hover == "gohome" {
		bord = colAccent
		tc = colAccent
	}
	bg, bord = a.tone("gohome", bg, bord)
	a.addHit("gohome", r, 1)
	g.roundRect(r.Left, r.Top, r.w(), r.h(), 15, bg, bord, 1)
	g.text("← 工具箱", r.Left, r.Top, r.w(), r.h(), 12, 600, tc, 1)

	d := a.ts
	if d == nil {
		return
	}
	t := toolByID(d.id)
	if t == nil {
		return
	}
	tx := tr.back.Right + 14
	g.text(t.title, tx, 78, 200, 30, 17, 700, colText, 0)
	dx := tx + g.textW(t.title, 17, 700) + 14
	g.text(t.desc, dx, 78, tr.foot.Right-dx, 30, 12, 500, colMuted, 0)
}

/* ---------------- 工具页主体 ---------------- */

func (a *App) drawToolPage(g *gfx, L *layout) {
	st := a.ts
	if st == nil {
		return
	}
	sp := specOf(st.id)
	if sp == nil {
		return
	}
	tr := a.toolRects(L)
	a.drawToolHead(g, L, tr)

	// ---- 左卡：输入文件 ----
	g.roundRect(tr.left.Left, tr.left.Top, tr.left.w(), tr.left.h(), cardRad, colSurface, colLine, 1)
	g.fill(tr.left.Left+18, tr.left.Top+15, 3, 14, colAccent)
	g.text("输入文件", tr.left.Left+28, tr.left.Top+12, 160, 22, 13, 700, colText, 0)
	if len(st.files) > 1 {
		g.text(fmt.Sprintf("%d 个", len(st.files)), tr.left.Left+28+g.textW("输入文件", 13, 700)+10, tr.left.Top+12, 60, 22, 11, 500, colMuted, 0)
	}
	// 右上角操作
	actR := rect{tr.left.Right - 16 - 96, tr.left.Top + 10, tr.left.Right - 16, tr.left.Top + 38}
	if len(st.files) > 0 {
		if sp.multi {
			clr := rect{actR.Left - 8 - 68, actR.Top, actR.Left - 8, actR.Bottom}
			a.toolBtn(g, "t:clear", "清空", clr, "ghost")
			a.toolBtn(g, "t:add", "＋ 添加文件", actR, "ghost")
		} else {
			a.toolBtn(g, "t:pick", "更换文件", actR, "ghost")
		}
	}

	body := tr.body
	if len(st.files) == 0 {
		a.drawToolDrop(g, sp, body)
	} else if !sp.multi {
		a.drawToolSingle(g, st, body)
	} else {
		a.drawToolFileList(g, st, body)
	}

	// ---- 右卡：参数 ----
	g.roundRect(tr.right.Left, tr.right.Top, tr.right.w(), tr.right.h(), cardRad, colSurface, colLine, 1)
	g.fill(tr.right.Left+18, tr.right.Top+15, 3, 14, colAccent)
	g.text("参数", tr.right.Left+28, tr.right.Top+12, 160, 22, 13, 700, colText, 0)
	a.drawToolParams(g, st, sp, tr.right)

	// ---- 底部：输出 / 进度 / 开始 ----
	a.drawToolFoot(g, st, sp, tr.foot, tr)
}

func (a *App) toolBtn(g *gfx, id, label string, r rect, kind string) {
	if kind != "off" {
		a.addHit(id, r, 1)
	}
	var bg, bord, tc uint32
	switch kind {
	case "primary":
		bg, bord, tc = colAccentFill, colAccentFill, colOnAccent
	case "danger":
		bg, bord, tc = colBtnBg, colDanger, colDanger
	case "off":
		bg, bord, tc = colBtnBg, colLine, colHint
	default:
		bg, bord, tc = colBtnBg, colLine, colText
	}
	if a.hover == id && kind != "primary" && kind != "off" {
		bord = colAccent
		tc = colAccent
	}
	if kind != "off" {
		bg, bord = a.tone(id, bg, bord)
	}
	dy := int32(0)
	if a.press == id {
		dy = 1
	}
	var rad int32 = btnRad
	if r.h() <= 30 {
		rad = smallRad
	}
	g.roundRect(r.Left, r.Top, r.w(), r.h(), rad, bg, bord, 1)
	weight := int32(700)
	if r.h() <= 30 {
		weight = 600
	}
	g.text(label, r.Left, r.Top+dy, r.w(), r.h(), 13, weight, tc, 1)
}

/* ---------------- 空状态拖放区 ---------------- */

func (a *App) drawToolDrop(g *gfx, sp *toolSpec, body rect) {
	d := acceptInfo(sp.accept)
	id := "t:drop"
	a.addHit(id, body, 1)
	bord := uint32(colLine)
	if a.hover == id || a.hover == "t:pick" {
		bord = colAccent
	}
	g.roundRect(body.Left, body.Top, body.w(), body.h(), 16, colCard, bord, 2)
	cx := body.Left + body.w()/2
	cy := body.Top + body.h()/2

	g.roundRect(cx-32, cy-92, 64, 64, 16, colSurface2, colLine, 1)
	// 加号图标
	g.fill(cx-3, cy-73, 6, 26, colAccent)
	g.fill(cx-13, cy-63, 26, 6, colAccent)

	dropMain := "点击或拖拽文件到此处"
	if sp.multi {
		dropMain = "点击、拖拽文件或文件夹到此处"
	}
	g.text(dropMain, body.Left, cy-16, body.w(), 28, 18, 700, colText, 1)
	dropSub := d.label
	if sp.multi {
		dropSub = d.label + "；文件夹会自动收集第一层里支持的文件"
	}
	g.text(dropSub, body.Left+20, cy+18, body.w()-40, 22, 12, 500, colMuted, 1)

	btn := rect{cx - 70, cy + 56, cx + 70, cy + 56 + 42}
	a.addHit("t:pick", btn, 1)
	bg, bd := uint32(colAccentFill), uint32(colAccentFill)
	bg, bd = a.tone("t:pick", bg, bd)
	dy := int32(0)
	if a.press == "t:pick" {
		dy = 1
	}
	g.roundRect(btn.Left, btn.Top, btn.w(), btn.h(), btnRad, bg, bd, 1)
	g.text("选择文件", btn.Left, btn.Top+dy, btn.w(), btn.h(), 14, 700, colOnAccent, 1)
}

/* ---------------- 单文件卡片 ---------------- */

func (a *App) drawToolSingle(g *gfx, st *toolState, body rect) {
	if st.preview != nil && toolSupportsPreview(st.id) {
		a.drawToolSinglePreview(g, st, specOf(st.id), body)
		return
	}
	f := st.files[0]
	name := filepath.Base(f)
	tile := rect{body.Left, body.Top, body.Right, body.Top + 108}
	if tile.Bottom > body.Bottom {
		tile.Bottom = body.Bottom
	}
	g.roundRect(tile.Left, tile.Top, tile.w(), tile.h(), 12, colCard, colLine, 1)
	// 文件图标块
	g.roundRect(tile.Left+16, tile.Top+18, 44, 44, 10, colSurface2, colLine, 1)
	ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(f), "."))
	if len(ext) > 4 {
		ext = ext[:4]
	}
	if ext == "" {
		ext = "FILE"
	}
	g.text(ext, tile.Left+16, tile.Top+18, 44, 44, 10, 700, colAccent, 1)

	g.text(name, tile.Left+74, tile.Top+18, tile.w()-90, 24, 14, 700, colText, 0)
	a.addTipHit(g, "tip:single:name", rect{tile.Left + 74, tile.Top + 18, tile.Left + 74 + tile.w() - 90, tile.Top + 42}, name, 14, 700)
	g.text(st.meta, tile.Left+74, tile.Top+44, tile.w()-90, 18, 12, 500, colMuted, 0)
	g.text(filepath.Dir(f), tile.Left+74, tile.Top+66, tile.w()-90, 18, 11, 500, colHint, 0)
	a.addTipHit(g, "tip:single:dir", rect{tile.Left + 74, tile.Top + 66, tile.Left + 74 + tile.w() - 90, tile.Top + 84}, filepath.Dir(f), 11, 500)

	// 下方留白提示
	if body.Bottom > tile.Bottom+24 {
		ty := tile.Bottom + 22
		g.circle(body.Left+6, ty+9, 3, colAccent)
		g.text(toolTip(st.id), body.Left+16, ty, body.w()-16, 18, 12, 500, colHint, 0)
	}
}

func toolTip(id string) string {
	switch id {
	case "trim":
		return "支持 00:01:05、1:05、65 三种写法；留空的起点/终点按开头/结尾处理"
	case "compress":
		return "质量档位越低压得越狠；原画分辨率不缩放，其余档位只缩不放"
	case "vconvert":
		return "所有格式都会重新编码；WebM 用 VP9 + Opus，体积更小转码更慢"
	case "vmerge":
		return "分辨率 / 帧率 / 编码一致时无损合并，不一致会自动统一转码后再拼"
	case "aextract":
		return "「原样复制」不解码不重压，导出速度最快"
	case "tomp3":
		return "从视频或音频里提取声音转成 MP3"
	case "amerge":
		return "编码一致时无损拼接，否则重新编码为所选格式"
	case "aconvert":
		return "FLAC / WAV 为无损格式，码率选项只对有损格式生效"
	case "imgmin":
		return "文件名加 _min 后缀；输出体积会显示在下方"
	case "heic":
		return "HEIC / HEIF 来自苹果设备；批量转换会在原目录生成 _conv 文件"
	case "img2pdf":
		return "按列表顺序合成；点每行「左转 / 右转」调整图片方向；A4 模式四周留白并居中"
	case "pdf2img":
		return "导出到原 PDF 旁边的「_pages」文件夹，文件名为「第N页」"
	case "pdfmg":
		return "合并模式可混入图片（按 A4 转为页面，可左转 / 右转）；拆出 / 删除模式只处理一个 PDF"
	}
	return ""
}

/* ---------------- 多文件列表 ---------------- */

func (a *App) drawToolFileList(g *gfx, st *toolState, body rect) {
	rowH, step := toolListRowMetrics(st.id)
	rich := pdfImageListMode(st.id)
	n := int32(len(st.files))
	vis := body.h() / step
	if vis < 1 {
		vis = 1
	}
	maxScroll := n - vis
	if maxScroll < 0 {
		maxScroll = 0
	}
	if st.fs > maxScroll {
		st.fs = maxScroll
	}
	if st.fs < 0 {
		st.fs = 0
	}
	a.addHit("t:list", body, 0)

	dcSave, _, _ := pSaveDC.Call(g.hdc)
	cr := g.rc(body.Left-2, body.Top-2, body.w()+4, body.h()+4)
	pIntersectClip.Call(g.hdc, uintptr(cr.Left), uintptr(cr.Top), uintptr(cr.Right), uintptr(cr.Bottom))
	a.hitClip = rect{body.Left - 2, body.Top - 2, body.Right + 2, body.Bottom + 2}
	a.hitClipOn = true

	for row := int32(0); row < vis && st.fs+row < n; row++ {
		i := int(st.fs + row)
		f := st.files[i]
		ry := body.Top + row*step
		r := rect{body.Left, ry, body.Right, ry + rowH}
		g.roundRect(r.Left, r.Top, r.w(), r.h(), 10, colCard, colLine, 1)
		// 序号
		g.text(fmt.Sprintf("%02d", i+1), r.Left+12, r.Top, 26, rowH, 11, 700, colAccent, 0)

		if rich {
			imgFile := isImageInputFile(f)
			rot := st.rotAt(i)
			box := rect{r.Left + 38, r.Top + (rowH-thumbBoxSize)/2, r.Left + 38 + thumbBoxSize, r.Top + (rowH-thumbBoxSize)/2 + thumbBoxSize}
			g.roundRect(box.Left, box.Top, box.w(), box.h(), 8, colSurface2, colLine, 1)
			if imgFile {
				if bm := st.thumbAt(f, rot); bm != nil {
					inner := rect{box.Left + 3, box.Top + 3, box.Right - 3, box.Bottom - 3}
					bm.blitPart(g.hdc, 0, 0, bm.W, bm.H, g.px(inner.Left), g.px(inner.Top), g.px(inner.w()), g.px(inner.h()))
				} else {
					g.text("IMG", box.Left, box.Top, box.w(), box.h(), 10, 700, colAccent, 1)
				}
			} else {
				g.text("PDF", box.Left, box.Top, box.w(), box.h(), 11, 700, colAccent, 1)
			}

			gap := int32(4)
			bw1 := int32(30)
			bRot := int32(42)
			total := bw1*3 + gap*2
			if imgFile {
				total = bw1*3 + bRot*2 + gap*4
			}
			bx := r.Right - 8 - total
			by := r.Top + (rowH-30)/2
			tx := box.Right + 12
			nw := bx - 10 - tx
			if nw < 40 {
				nw = 40
			}
			g.text(filepath.Base(f), tx, r.Top+12, nw, 20, 13, 600, colText, 0)
			a.addTipHit(g, fmt.Sprintf("tip:row:%d", i), rect{tx, r.Top + 12, tx + nw, r.Top + 32}, filepath.Base(f), 13, 600)
			meta := fmt.Sprintf("%s · %s", strings.ToUpper(strings.TrimPrefix(filepath.Ext(f), ".")), humanSize(statSize(f)))
			if imgFile {
				meta += " · " + rotLabel(rot)
			}
			g.text(meta, tx, r.Top+38, nw, 16, 10, 500, colHint, 0)

			up := rect{bx, by, bx + bw1, by + 30}
			bx = up.Right + gap
			dn := rect{bx, by, bx + bw1, by + 30}
			bx = dn.Right + gap
			a.miniBtn(g, fmt.Sprintf("t:up:%d", i), up, "↑", i > 0)
			a.miniBtn(g, fmt.Sprintf("t:down:%d", i), dn, "↓", i < len(st.files)-1)
			if imgFile {
				rl := rect{bx, by, bx + bRot, by + 30}
				bx = rl.Right + gap
				rr := rect{bx, by, bx + bRot, by + 30}
				bx = rr.Right + gap
				a.miniBtn(g, fmt.Sprintf("t:rotl:%d", i), rl, "左转", true)
				a.miniBtn(g, fmt.Sprintf("t:rotr:%d", i), rr, "右转", true)
			}
			rm := rect{bx, by, bx + bw1, by + 30}
			a.miniBtn(g, fmt.Sprintf("t:rm:%d", i), rm, "✕", true)
		} else {
			// 名称 + 大小
			bw := int32(3 * 32)
			nw := r.w() - 44 - bw - 16
			g.text(filepath.Base(f), r.Left+42, r.Top+5, nw, 20, 13, 600, colText, 0)
			a.addTipHit(g, fmt.Sprintf("tip:row:%d", i), rect{r.Left + 42, r.Top + 5, r.Left + 42 + nw, r.Top + 25}, filepath.Base(f), 13, 600)
			g.text(fmt.Sprintf("%s · %s", strings.ToUpper(strings.TrimPrefix(filepath.Ext(f), ".")), humanSize(statSize(f))), r.Left+42, r.Top+24, nw, 16, 10, 500, colHint, 0)

			// 三个小按钮：↑ ↓ ✕
			bw1 := int32(30)
			gap := int32(4)
			bx := r.Right - 8 - (bw1*3 + gap*2)
			up := rect{bx, r.Top + 9, bx + bw1, r.Top + 9 + 30}
			dn := rect{up.Right + gap, up.Top, up.Right + gap + bw1, up.Bottom}
			rm := rect{dn.Right + gap, up.Top, dn.Right + gap + bw1, up.Bottom}
			a.miniBtn(g, fmt.Sprintf("t:up:%d", i), up, "↑", i > 0)
			a.miniBtn(g, fmt.Sprintf("t:down:%d", i), dn, "↓", i < len(st.files)-1)
			a.miniBtn(g, fmt.Sprintf("t:rm:%d", i), rm, "✕", true)
		}
	}
	a.hitClipOn = false
	pRestoreDC.Call(g.hdc, dcSave)

	// 列表滚动条
	if maxScroll > 0 {
		barH := body.h() * vis / n
		if barH < 30 {
			barH = 30
		}
		barY := body.Top + int32(float64(body.h()-barH)*float64(st.fs)/float64(maxScroll))
		bc := uint32(colLine)
		if a.hover == "t:list" || a.drag == "tlistbar" {
			bc = colActive
		}
		a.addHit("t:listbar", rect{body.Right - 10, barY, body.Right + 4, barY + barH}, 1)
		g.roundRect(body.Right-6, barY, 6, barH, 3, bc, 0, 0)
	}
}

func (a *App) miniBtn(g *gfx, id string, r rect, label string, enabled bool) {
	if enabled {
		a.addHit(id, r, 1)
	}
	bg := uint32(colSurface2)
	bd := uint32(colLine)
	tc := uint32(colMuted2)
	if !enabled {
		tc = colHint
	} else {
		if a.hover == id {
			bd = colAccent
			tc = colAccent
		}
		bg, bd = a.tone(id, bg, bd)
	}
	g.roundRect(r.Left, r.Top, r.w(), r.h(), 7, bg, bd, 1)
	g.text(label, r.Left, r.Top, r.w(), r.h(), 12, 700, tc, 1)
}

/* ---------------- 参数区 ---------------- */

func (a *App) drawToolParams(g *gfx, st *toolState, sp *toolSpec, card rect) {
	x0 := card.Left + 18
	w := card.w() - 36
	xEnd := x0 + w
	y := card.Top + 52

	label := func(s string, yy int32) {
		g.text(s, x0, yy, w, 18, 11, 700, colMuted, 0)
	}

	// 无参数工具（如 vmerge）：右卡不能只留一块空白，给出空态说明
	if len(sp.opts) == 0 && len(sp.texts) == 0 && sp.slider == nil {
		top := card.Top + 74
		ic := rect{x0 + w/2 - 18, top, x0 + w/2 + 18, top + 36}
		g.roundRect(ic.Left, ic.Top, 36, 36, 10, colSurface2, colLine, 1)
		g.text("✓", ic.Left, ic.Top, 36, 36, 16, 700, colAccent, 1)
		g.text("无需调整参数", x0, top+48, w, 22, 14, 700, colText, 1)
		if st.id == "vmerge" {
			g.text("按左侧列表从上到下的顺序合并", x0, top+80, w, 18, 12, 500, colMuted, 1)
			g.text("可用 ↑ ↓ 调整顺序", x0, top+101, w, 18, 12, 500, colMuted, 1)
			g.text("参数一致时无损拼接，不一致会自动转码", x0, top+128, w, 18, 11, 500, colHint, 1)
		} else {
			g.text("选好文件后直接开始处理即可", x0, top+80, w, 18, 12, 500, colMuted, 1)
		}
		y = top + 172
	}

	for _, o := range sp.opts {
		if y+18+chipH+14 > card.Bottom-8 {
			return
		}
		label(o.label, y)
		y += 22
		cx := x0
		for i, c := range o.choices {
			cw := g.textW(c, 12, 500) + 26
			if cx+cw > xEnd && cx > x0 {
				cx = x0
				y += chipH + 8
			}
			a.chip(g, fmt.Sprintf("t:opt:%s:%d", o.key, i), c, cx, y, cw, st.opt[o.key] == i)
			cx += cw + 7
		}
		y += chipH + 16
	}

	for _, td := range sp.texts {
		if y+18+20+inputH+14 > card.Bottom-8 {
			return
		}
		label(td.label, y)
		y += 20
		in := rect{x0, y, x0 + w, y + inputH}
		id := "t:txt:" + td.key
		a.addHit(id, in, 2)
		bord := uint32(colLine)
		if a.focus == "t:"+td.key {
			bord = colAccent
		}
		g.roundRect(in.Left, in.Top, in.w(), in.h(), smallRad, colCard, bord, 1)
		val := st.texts[td.key]
		txt := val
		if a.focus == "t:"+td.key && int64(nowMs()/500)%2 == 0 {
			txt += "|"
		}
		tw := in.w() - 22
		if val != "" {
			tw = in.w() - 44
		}
		g.text(txt, in.Left+11, in.Top, tw, in.h(), 13, 500, colText, 0)
		if val == "" {
			g.text(td.ph, in.Left+11, in.Top, in.w()-22, in.h(), 12, 500, colHint, 0)
		}
		if val != "" {
			// 右侧小 ✕：点一下清空当前字段，方便重填
			cid := "t:clr:" + td.key
			cr := rect{in.Right - 28, in.Top + 5, in.Right - 6, in.Bottom - 5}
			a.addHit(cid, cr, 3)
			cbg := uint32(0)
			ctc := uint32(colHint)
			if a.hover == cid {
				cbg = colBtnBg
				ctc = colAccent
			}
			if a.press == cid {
				cbg = colActive
			}
			if cbg != 0 {
				g.roundRect(cr.Left, cr.Top, cr.w(), cr.h(), smallRad, cbg, 0, 0)
			}
			g.text("✕", cr.Left, cr.Top, cr.w(), cr.h(), 11, 600, ctc, 1)
		}
		y += inputH + 16
	}

	if st.id == "trim" && st.preview != nil && st.preview.hasVideo && !st.running {
		if y+18+22+chipH+44 <= card.Bottom-8 {
			label("按当前画面设置", y)
			y += 22
			cx := x0
			for _, c := range []struct{ id, text string }{
				{"t:mark:in", "设为起点"},
				{"t:mark:out", "设为终点"},
			} {
				cw := g.textW(c.text, 12, 500) + 26
				a.chip(g, c.id, c.text, cx, y, cw, false)
				cx += cw + 7
			}
			y += chipH + 14
			c := uint32(colHint)
			g.text("左/右键 逐帧 · Shift+左/右 1 秒", x0, y, w, 16, 11, 500, c, 0)
			y += 17
			g.text("I 设起点 · O 设终点 · 双击手柄清除", x0, y, w, 16, 11, 500, c, 0)
			y += 22
		}
	}

	if sp.slider != nil {
		sl := sp.slider
		if y+18+30 > card.Bottom-8 {
			return
		}
		label(sl.label, y)
		g.text(strconv.Itoa(st.slider), x0, y, w, 18, 12, 700, colAccent, 2)
		y += 24
		tr := rect{x0 + 8, y + 6, x0 + w - 8, y + 12}
		a.sliderTrack = rect{tr.Left, tr.Top, tr.Right, tr.Bottom}
		a.addHit("t:slider", rect{tr.Left - 10, tr.Top - 10, tr.Right + 10, tr.Bottom + 10}, 1)
		g.roundRect(tr.Left, tr.Top, tr.w(), 6, 3, colLine, 0, 0)
		f := float64(st.slider-sl.min) / float64(sl.max-sl.min)
		if f < 0 {
			f = 0
		}
		if f > 1 {
			f = 1
		}
		fw := int32(float64(tr.w()) * f)
		if fw > 0 {
			g.roundRect(tr.Left, tr.Top, fw, 6, 3, colAccent2, 0, 0)
		}
		kx := tr.Left + fw
		g.circle(kx, tr.Top+3, 8, colWhite)
		g.circle(kx, tr.Top+3, 5, colAccent)
		// 刻度值
		g.text(strconv.Itoa(sl.min), tr.Left, tr.Bottom+8, 40, 16, 10, 500, colHint, 0)
		g.text(strconv.Itoa(sl.max), tr.Right-40, tr.Bottom+8, 40, 16, 10, 500, colHint, 2)
		y += 44
	}

	// 使用提示：预览版把原来文件卡下方的提示挪到这里
	if st.preview != nil && st.preview.hasVideo && !st.running {
		if tip := toolTip(st.id); tip != "" && y+46 < card.Bottom-36 {
			g.hline(x0, y+4, w, colLine)
			g.textWrap(tip, x0, y+14, w, 44, 11, 500, colHint)
			y += 62
		}
	}

	// 底部快捷键提示
	if card.Bottom-8-y > 26 {
		g.text("Esc 返回工具箱", x0, card.Bottom-30, w, 18, 11, 500, colHint, 0)
	}
}

/* ---------------- 底部操作条 ---------------- */

func (a *App) drawToolFoot(g *gfx, st *toolState, sp *toolSpec, foot rect, tr toolRects) {
	g.roundRect(foot.Left, foot.Top, foot.w(), foot.h(), 14, colSurface, colLine, 1)

	// 右侧按钮区
	btnH := int32(42)
	by := foot.Top + (foot.h()-btnH)/2
	var bwTotal int32
	type bdef struct{ id, label, kind string }
	var btns []bdef
	switch {
	case st.running:
		btns = []bdef{{"t:cancel", "取消", "danger"}}
	case st.done:
		if st.outFile != "" {
			btns = append(btns, bdef{"t:openfile", "打开文件", "ghost"})
		}
		btns = append(btns, bdef{"t:open", "打开所在位置", "ghost"}, bdef{"t:again", "再做一个", "ghost"})
	default:
		kind := "primary"
		if len(st.files) == 0 {
			kind = "off"
		}
		btns = []bdef{{"t:start", "开始处理", kind}}
	}
	for _, b := range btns {
		bw := g.textW(b.label, 13, 700) + 44
		if b.kind == "primary" {
			bw = 150
		}
		if bw < 72 {
			bw = 72
		}
		bwTotal += bw
	}
	gap := int32(10)
	bwTotal += gap * int32(len(btns)-1)
	bx := foot.Right - 18 - bwTotal
	for _, b := range btns {
		bw := g.textW(b.label, 13, 700) + 44
		if b.kind == "primary" {
			bw = 150
		}
		if bw < 72 {
			bw = 72
		}
		a.toolBtn(g, b.id, b.label, rect{bx, by, bx + bw, by + btnH}, b.kind)
		bx += bw + gap
	}

	// 左侧文字区
	tx := foot.Left + 18
	tw := foot.Right - 18 - bwTotal - 18 - tx
	if tw < 80 {
		tw = 80
	}
	line1 := ""
	c1 := uint32(colText)
	if st.errMsg == "已取消" {
		line1 = "已取消"
		c1 = colMuted
	} else if st.errMsg != "" {
		line1 = "✗ " + st.errMsg
		c1 = colDanger
	} else if st.done {
		line1 = "✓ " + st.status
		c1 = colGreen
	} else if st.running {
		pct := st.pct
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		line1 = fmt.Sprintf("%s  %d%%", nz(st.status, "处理中…"), pct)
		c1 = colAccent
	} else {
		// 预计输出
		opts := map[string]string{}
		for _, o := range sp.opts {
			opts[o.key] = st.optVal(st.id, o.key)
		}
		if p, ok := planOutPath(st.id, st.files, opts); ok {
			line1 = "输出：" + filepath.Base(p) + "（原文件同目录）"
			c1 = colMuted
		} else {
			line1 = "输出到原文件所在文件夹"
			c1 = colMuted
		}
	}
	g.text(line1, tx, foot.Top+11, tw, 22, 12, 600, c1, 0)

	// 第二行：进度条或说明
	l2y := foot.Top + 40
	if st.running {
		barW := tw
		if barW > 420 {
			barW = 420
		}
		pct := st.pct
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		g.roundRect(tx, l2y+4, barW, 7, 3, colLine, 0, 0)
		pw := int32(float64(barW) * float64(pct) / 100)
		if pw > 0 {
			g.roundRect(tx, l2y+4, pw, 7, 3, colAccent, 0, 0)
		}
	} else {
		l2 := "点「开始处理」后生成的文件保存在原文件所在文件夹"
		if st.done {
			op := st.outFile
			if op == "" {
				op = st.outDir
			}
			l2 = op
		} else if st.errMsg == "已取消" {
			l2 = "任务已取消，文件没有改动"
		} else if st.errMsg != "" {
			l2 = "检查一下文件或参数后重试"
		}
		g.text(l2, tx, l2y, tw, 18, 11, 500, colHint, 0)
	}
}

/* ---------------- 文件元信息（选择文件时算一次） ---------------- */

func fileMeta(path string) string {
	sz := humanSize(statSize(path))
	ext := strings.ToLower(filepath.Ext(path))
	isMedia := false
	for _, e := range extVideo {
		if e == ext {
			isMedia = true
			break
		}
	}
	if !isMedia {
		for _, e := range extAudio {
			if e == ext {
				isMedia = true
				break
			}
		}
	}
	if isMedia {
		info := ffmpeg.ProbeMedia(path)
		if info.OK {
			dur := ""
			if info.Duration > 0 {
				dur = " · " + fmtDurShort(info.Duration)
			}
			if info.HasVideo {
				return fmt.Sprintf("%d×%d · %.1f fps%s · %s", info.Width, info.Height, info.FPS, dur, sz)
			}
			if info.HasAudio {
				return fmt.Sprintf("%s · %s%s", strings.ToUpper(nz(info.ACodec, "音频")), nz(info.AChannels, ""), dur) + " · " + sz
			}
		}
	}
	return sz
}

func fmtDurShort(t float64) string {
	if t < 0 {
		t = 0
	}
	if t >= 3600 {
		h := int(t) / 3600
		m := (int(t) % 3600) / 60
		s := int(t) % 60
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	m := int(t) / 60
	s := t - float64(m*60)
	return fmt.Sprintf("%d:%04.1f", m, s)
}

/* ---------------- 交互动作 ---------------- */

func (a *App) openTool(id string) {
	a.dropToolPreview(a.ts)
	if a.ts != nil {
		a.ts.dropThumbs()
	}
	if id == "grab" {
		a.view = ""
		a.ts = nil
		a.focus = ""
		a.drag = ""
		pInvalidateRect.Call(a.hwnd, 0, 0)
		return
	}
	if specOf(id) == nil {
		return
	}
	a.view = "tool"
	a.ts = newToolState(id)
	a.focus = ""
	a.drag = ""
	a.scroll = 0
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func (a *App) goHome() {
	if a.ts != nil && a.ts.running {
		a.showToast("任务进行中，先点「取消」再返回")
		return
	}
	a.view = "home"
	a.dropToolPreview(a.ts)
	if a.ts != nil {
		a.ts.dropThumbs()
	}
	a.ts = nil
	a.focus = ""
	a.drag = ""
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func (a *App) setToolFiles(paths []string, appendMode bool) {
	st := a.ts
	if st == nil {
		return
	}
	sp := specOf(st.id)
	if sp == nil {
		return
	}
	if appendMode && sp.multi {
		seen := map[string]bool{}
		for _, f := range st.files {
			seen[strings.ToLower(f)] = true
		}
		for _, p := range paths {
			if !seen[strings.ToLower(p)] {
				st.ensureRots()
				st.files = append(st.files, p)
				st.rots = append(st.rots, 0)
				seen[strings.ToLower(p)] = true
			}
		}
	} else {
		seen := map[string]bool{}
		uniq := make([]string, 0, len(paths))
		for _, p := range paths {
			k := strings.ToLower(p)
			if !seen[k] {
				seen[k] = true
				uniq = append(uniq, p)
			}
		}
		st.files = uniq
		st.fs = 0
		st.rots = make([]int, len(uniq))
	}
	st.ensureRots()
	st.retainThumbs()
	st.done = false
	st.errMsg = ""
	st.pct = 0
	st.status = ""
	st.outFile, st.outDir = "", ""
	if len(st.files) > 0 {
		st.meta = fileMeta(st.files[0])
	} else {
		st.meta = ""
	}
	a.resetToolPreview(st)
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func (a *App) toolClick(id string) {
	st := a.ts
	if st == nil {
		return
	}
	sp := specOf(st.id)
	if sp == nil {
		return
	}
	switch {
	case id == "t:pick" || id == "t:add" || id == "t:drop":
		if st.running {
			a.showToast("任务进行中，先取消再换文件")
			return
		}
		d := acceptInfo(sp.accept)
		paths := a.pickAnyFiles(d.title, d.filterString(), sp.multi)
		if len(paths) > 0 {
			a.setToolFiles(paths, id == "t:add")
		}
	case id == "t:clear":
		if st.running {
			a.showToast("任务进行中，先取消再清空")
			return
		}
		a.setToolFiles(nil, false)
	case strings.HasPrefix(id, "t:opt:"):
		if st.running {
			return
		}
		rest := id[6:]
		i := strings.LastIndex(rest, ":")
		if i <= 0 {
			return
		}
		key := rest[:i]
		idx, err := strconv.Atoi(rest[i+1:])
		if err != nil {
			return
		}
		st.opt[key] = idx
		st.done = false
		st.errMsg = ""
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case strings.HasPrefix(id, "t:rotl:"), strings.HasPrefix(id, "t:rotr:"):
		if st.running {
			a.showToast("任务进行中，先取消再调整")
			return
		}
		if !pdfImageListMode(st.id) {
			return
		}
		parts := strings.Split(id, ":")
		if len(parts) < 3 {
			return
		}
		idx, err := strconv.Atoi(parts[2])
		if err != nil || idx < 0 || idx >= len(st.files) || !isImageInputFile(st.files[idx]) {
			return
		}
		st.ensureRots()
		if parts[1] == "rotl" {
			st.rots[idx] = normalizeDeg(st.rots[idx] - 90)
		} else {
			st.rots[idx] = normalizeDeg(st.rots[idx] + 90)
		}
		st.done = false
		st.errMsg = ""
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case strings.HasPrefix(id, "t:up:"), strings.HasPrefix(id, "t:down:"), strings.HasPrefix(id, "t:rm:"):
		if st.running {
			a.showToast("任务进行中，先取消再调整")
			return
		}
		parts := strings.Split(id, ":")
		if len(parts) < 3 {
			return
		}
		idx, err := strconv.Atoi(parts[2])
		if err != nil || idx < 0 || idx >= len(st.files) {
			return
		}
		st.ensureRots()
		switch parts[1] {
		case "up":
			if idx > 0 {
				st.files[idx-1], st.files[idx] = st.files[idx], st.files[idx-1]
				st.rots[idx-1], st.rots[idx] = st.rots[idx], st.rots[idx-1]
			}
		case "down":
			if idx < len(st.files)-1 {
				st.files[idx+1], st.files[idx] = st.files[idx], st.files[idx+1]
				st.rots[idx+1], st.rots[idx] = st.rots[idx], st.rots[idx+1]
			}
		case "rm":
			st.files = append(st.files[:idx], st.files[idx+1:]...)
			st.rots = append(st.rots[:idx], st.rots[idx+1:]...)
			if idx < int(st.fs) {
				st.fs--
			}
		}
		st.retainThumbs()
		st.meta = ""
		if len(st.files) > 0 {
			st.meta = fileMeta(st.files[0])
		}
		st.done = false
		st.errMsg = ""
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case strings.HasPrefix(id, "t:clr:"):
		if st.running {
			return
		}
		key := id[6:]
		st.texts[key] = ""
		st.done = false
		st.errMsg = ""
		a.focus = "t:" + key
		pSetFocus.Call(a.hwnd)
		pInvalidateRect.Call(a.hwnd, 0, 0)
	case id == "t:mark:in" || id == "t:mark:out":
		if st.running || st.id != "trim" {
			return
		}
		if id == "t:mark:in" {
			a.toolTrimMark(st, "in")
		} else {
			a.toolTrimMark(st, "out")
		}
	case id == "t:start":
		a.startTool()
	case id == "t:cancel":
		a.cancelTool()
	case id == "t:again":
		a.againTool()
	case id == "t:openfile":
		if st.outFile != "" {
			openPath(st.outFile)
		}
	case id == "t:open":
		if st.outFile != "" {
			revealPath(st.outFile)
		} else if st.outDir != "" {
			openPath(st.outDir)
		}
	}
}

// toolSliderTo 拖动或点击质量滑块
func (a *App) toolSliderTo(x int32) {
	st := a.ts
	if st == nil || st.running {
		return
	}
	sp := specOf(st.id)
	if sp == nil || sp.slider == nil {
		return
	}
	tr := a.sliderTrack
	if tr.w() <= 1 {
		return
	}
	f := float64(x-tr.Left) / float64(tr.w())
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	v := int(math.Round(float64(sp.slider.min) + f*float64(sp.slider.max-sp.slider.min)))
	if v < sp.slider.min {
		v = sp.slider.min
	}
	if v > sp.slider.max {
		v = sp.slider.max
	}
	st.slider = v
	st.done = false
	st.errMsg = ""
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

// toolListScroll 滚多文件列表
func (a *App) toolListScroll(y, delta int32) bool {
	st := a.ts
	if st == nil || a.view != "tool" {
		return false
	}
	L := a.layout()
	tr := a.toolRects(L)
	if !tr.body.in(a.mouseX, a.mouseY) {
		return false
	}
	_, step := toolListRowMetrics(st.id)
	vis := tr.body.h() / step
	if vis < 1 {
		vis = 1
	}
	maxScroll := int32(len(st.files)) - vis
	if maxScroll <= 0 {
		return true
	}
	st.fs -= delta * 2
	if st.fs < 0 {
		st.fs = 0
	}
	if st.fs > maxScroll {
		st.fs = maxScroll
	}
	pInvalidateRect.Call(a.hwnd, 0, 0)
	return true
}

// toolFocusText 是否正在编辑工具页的文本框
func (a *App) toolFocusKey() string {
	if strings.HasPrefix(a.focus, "t:") {
		return a.focus[2:]
	}
	return ""
}

// toolTextNumeric 当前聚焦的文本框是否只收数字类字符
func (a *App) toolTextNumeric(key string) bool {
	st := a.ts
	if st == nil {
		return false
	}
	sp := specOf(st.id)
	if sp == nil {
		return false
	}
	for _, td := range sp.texts {
		if td.key == key {
			return td.numeric
		}
	}
	return false
}

// toolChar 工具页文本框输入单个字符
func (a *App) toolChar(key string, r rune) {
	a.toolTextAdd(key, string(r))
}

// toolTextAdd 往工具页文本框追加一段文字：逐字过滤，中文标点自动转半角，超长或非法字符直接跳过
func (a *App) toolTextAdd(key, raw string) {
	st := a.ts
	if st == nil {
		return
	}
	sp := specOf(st.id)
	if sp == nil {
		return
	}
	found, numeric := false, false
	for _, td := range sp.texts {
		if td.key == key {
			found, numeric = true, td.numeric
		}
	}
	if !found || raw == "" {
		return
	}
	cur := st.texts[key]
	changed := false
	for _, r := range raw {
		if r < 32 || r == 127 {
			continue
		}
		if numeric {
			switch r {
			case '：':
				r = ':'
			case '。':
				r = '.'
			case '，', '、':
				r = ','
			}
			if !((r >= '0' && r <= '9') || r == ':' || r == '.' || r == ',' || r == '-' || r == ' ') {
				continue
			}
		}
		if len([]rune(cur)) >= 32 {
			break
		}
		cur += string(r)
		changed = true
	}
	if !changed {
		return
	}
	st.texts[key] = cur
	st.done = false
	st.errMsg = ""
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

// toolListBarTo 拖文件列表滚动条
func (a *App) toolListBarTo(y int32) {
	st := a.ts
	if st == nil {
		return
	}
	L := a.layout()
	tr := a.toolRects(L)
	_, step := toolListRowMetrics(st.id)
	vis := tr.body.h() / step
	if vis < 1 {
		vis = 1
	}
	maxScroll := int32(len(st.files)) - vis
	if maxScroll <= 0 || tr.body.h() <= 0 {
		return
	}
	f := float64(y-tr.body.Top) / float64(tr.body.h())
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	st.fs = int32(f * float64(maxScroll))
	pInvalidateRect.Call(a.hwnd, 0, 0)
}
