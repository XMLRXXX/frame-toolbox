//go:build windows

package app

import (
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
)

// drawPanel 右栏：取帧参数 + 输出设置
func (a *App) drawPanel(g *gfx, L *layout) {
	p := L.right
	// 高度铺满整栏，三块卡片的底边对齐
	ph := p.h()
	g.roundRect(p.Left, p.Top, p.w(), ph, cardRad, colSurface, colLine, 1)

	x0 := p.Left + 22
	w := p.w() - 44
	y := p.Top + 22

	// 标题 1
	g.fill(x0, y+3, 3, 13, colAccent)
	g.text("提取多帧", x0+10, y, w-10, 20, 15, 700, colText, 0)
	y += 30

	// 取帧方式
	a.panelLabel(g, "取帧方式", x0, y, w)
	y += 20

	modes := []struct{ id, label string }{
		{"sec", "每 N 秒"},
		{"frame", "每 N 帧"},
		{"time", "指定时间"},
		{"uniform", "均匀间隔"},
		{"key", "关键帧"},
	}
	var cx int32 = x0
	for _, m := range modes {
		cw := g.textW(m.label, 12, 500) + 28
		if cx > x0 && cx+cw > x0+w {
			cx = x0
			y += 34
		}
		a.chip(g, "mode:"+m.id, m.label, cx, y, cw, a.mode == m.id)
		cx += cw + 7
	}
	y += 34 + 4

	// 快捷秒数（仅每 N 秒）
	if a.mode == "sec" {
		quicks := []string{"0.5", "1", "2", "5"}
		var qx int32 = x0
		for _, q := range quicks {
			label := q
			if !strings.Contains(q, ".") {
				label = q + " 秒"
			} else {
				label = q + " 秒"
			}
			qw := g.textW(label, 12, 500) + 24
			a.chip(g, "quick:"+q, label, qx, y, qw, a.modeVal == q)
			qx += qw + 7
		}
		y += 34 + 4
	}

	// 输入框 / 关键帧状态
	if a.mode == "key" {
		a.keyBox(g, x0, y, w)
		y += 46 + 12
	} else {
		// 输入框
		switch a.mode {
		case "sec":
			a.panelLabel(g, "帧间隔秒数", x0, y, w)
		case "frame":
			a.panelLabel(g, "帧间隔数", x0, y, w)
		case "time":
			a.panelLabel(g, "时间点（逗号分隔，单位秒）", x0, y, w)
		case "uniform":
			a.panelLabel(g, "均分张数", x0, y, w)
		}
		y += 20
		val := a.inputText()
		in := rect{x0, y, x0 + w, y + inputH}
		a.addHit("input", in, 2)
		bord := uint32(colLine)
		if a.focus == "input" {
			bord = uint32(colAccent)
		}
		g.roundRect(in.Left, in.Top, in.w(), in.h(), smallRad, colInput, bord, 1)
		txt := val
		if a.focus == "input" && int64(nowMs()/500)%2 == 0 {
			txt += "|"
		}
		g.text(txt, in.Left+11, in.Top, in.w()-22, in.h(), 13, 500, colText, 0)
		if val == "" {
			g.text(a.inputPlaceholder(), in.Left+11, in.Top, in.w()-22, in.h(), 13, 500, colHint, 0)
		}
		y += inputH + 12
	}

	// 时间区间
	a.rangeBlock(g, x0, y, w)
	y += 78

	// 预计
	if a.ready {
		n := len(a.currentPlan())
		est := rect{x0, y, x0 + w, y + 42}
		g.roundRect(est.Left, est.Top, est.w(), est.h(), 8, colSurface2, colLine, 1)
		pre := "将添加 "
		mtw := g.textW(pre, 12, 500)
		ntw := g.textW(strconv.Itoa(n), 12, 700)
		stw := g.textW(" 帧到网格", 12, 500)
		sx := est.Left + (est.w()-mtw-ntw-stw)/2
		g.text(pre, sx, est.Top, mtw+4, est.h(), 12, 500, colMuted, 0)
		g.text(strconv.Itoa(n), sx+mtw, est.Top, ntw+4, est.h(), 12, 700, colAccent, 0)
		g.text(" 帧到网格", sx+mtw+ntw, est.Top, stw+6, est.h(), 12, 500, colMuted, 0)
		y += 42 + 12
	}

	// 批量按钮：抽帧中同一位置就是「取消」，所以任何时候都要挂命中区
	b := rect{x0, y, x0 + w, y + 44}
	if a.ready {
		a.addHit("batch", b, 1)
	}
	bg := uint32(colAccentFill)
	tc := uint32(colOnAccent)
	if !a.ready {
		bg = uint32(colSurface2)
		tc = uint32(colHint)
	}
	if a.busy == "batch" {
		bg = uint32(colDanger)
		tc = uint32(colWhite)
	} else if a.ready {
		bg, _ = a.tone("batch", bg, bg)
	}
	g.roundRect(b.Left, b.Top, b.w(), b.h(), btnRad, bg, 0, 0)
	label := "+ 批量添加帧"
	if a.busy == "batch" {
		label = "取消（正在抽帧）"
		if a.stopping {
			label = "正在停止…"
		}
	}
	g.text(label, b.Left, b.Top, b.w(), b.h(), 14, 700, tc, 1)
	y += 44

	// 进度
	if a.busy == "batch" && a.progMax > 0 {
		y += 8
		a.progressBar(g, x0, y, w)
		y += 24
	}

	y += 12
	g.hline(x0, y, w, colLine)
	y += 18

	// 输出设置
	g.fill(x0, y+3, 3, 13, colAccent)
	g.text("输出设置", x0+10, y, w-10, 20, 15, 700, colText, 0)
	y += 30

	a.panelLabel(g, "格式", x0, y, w)
	y += 20
	fmts := []struct{ id, label string }{{"png", "PNG"}, {"jpg", "JPG"}, {"webp", "WebP"}}
	var fx int32 = x0
	for _, f := range fmts {
		fw := g.textW(f.label, 12, 500) + 26
		a.chip(g, "fmt:"+f.id, f.label, fx, y, fw, a.format == f.id)
		fx += fw + 7
	}
	y += 34 + 4

	a.panelLabel(g, "尺寸", x0, y, w)
	y += 20
	sizes := []string{"原始", "≤1920", "≤1280"}
	var sxx int32 = x0
	for i, s := range sizes {
		sw := g.textW(s, 12, 500) + 24
		a.chip(g, "size:"+strconv.Itoa(i), s, sxx, y, sw, a.sizeSel == i)
		sxx += sw + 7
	}
	y += 34 + 4

	a.panelLabel(g, "假设视频帧率", x0, y, w)
	y += 20
	fpss := []string{"30", "60", "24", "25"}
	var pxx int32 = x0
	for i, f := range fpss {
		fw := g.textW(f, 12, 500) + 24
		a.chip(g, "fps:"+strconv.Itoa(i), f, pxx, y, fw, a.fpsSel == i)
		pxx += fw + 7
	}
	y += 34

	// 导出目录提示：直接落到视频同目录下的 xxx_frames
	if a.ready {
		tip := fmt.Sprintf("导出到 %s_frames\\", fileBase(a.name))
		g.text(tip, x0, y-4, w, 18, 11, 500, colHint, 0)
	}

	// 媒体信息：补在输出设置下面，别让这儿空一大片
	if a.ready {
		a.mediaBox(g, x0, y+14, w, p.Top+ph-52)
	}

	// 底部状态
	if y+40 < p.Top+ph {
		yy := p.Top + ph - 34
		g.hline(x0, yy-10, w, colLine)
		state := "内置 ffmpeg 就绪"
		c := uint32(colGreen)
		if !a.ffReady {
			state = "内置 ffmpeg 缺失"
			c = uint32(colDanger)
		}
		g.circle(x0+3, yy+9, 3, c)
		g.text(state, x0+12, yy, w-40, 20, 11, 500, colMuted, 0)
		ver := "v" + appVersion
		vw := g.textW(ver, 11, 500) + 8
		g.text(ver, x0+w-vw, yy, vw, 20, 11, 500, colHint, 2)
	}
}

func (a *App) panelLabel(g *gfx, s string, x, y, w int32) {
	g.text(s, x, y, w, 18, 11, 700, colMuted, 0)
}

// tone 悬停/按下统一状态：中性按钮用 hover 底，品牌主按钮换深一档品牌色
func (a *App) tone(id string, bg, bord uint32) (uint32, uint32) {
	switch {
	case a.press == id:
		if bg == colAccentFill {
			return mix(colAccentFill, colBlack, 0.16), colAccentFill
		}
		if bg == colBtnBg || bg == colSurface {
			return colActive, bord
		}
		return mix(bg, colBlack, 0.10), bord
	case a.hover == id:
		if bg == colAccentFill {
			return colAccentHov, colAccentHov
		}
		if bg == colBtnBg || bg == colSurface || bg == colHover {
			return colHover, bord
		}
	}
	return bg, bord
}

func (a *App) chip(g *gfx, id, label string, x, y, w int32, active bool) {
	r := rect{x, y, x + w, y + chipH}
	a.addHit(id, r, 1)
	bg := uint32(colBtnBg)
	bord := uint32(colLine)
	tc := uint32(colMuted2)
	if active {
		bg = colSegSel
		bord = colSegSel
		tc = colSegTxt
	} else if a.hover == id {
		bg = colHover
		bord = colAccent
		tc = colText
	}
	bg, bord = a.tone(id, bg, bord)
	dy := int32(0)
	if a.press == id {
		dy = 1 // 按下时字跟着沉一格
	}
	g.roundRect(r.Left, r.Top, r.w(), r.h(), smallRad, bg, bord, 1)
	g.text(label, r.Left, r.Top+dy, r.w(), r.h(), 12, boolWeight(active), tc, 1)
}

func boolWeight(b bool) int32 {
	if b {
		return 700
	}
	return 500
}

func (a *App) progressBar(g *gfx, x, y, w int32) {
	g.roundRect(x, y, w, 6, 3, colLine, 0, 0)
	if a.progMax <= 0 {
		return
	}
	f := float64(a.progCur) / float64(a.progMax)
	if f > 1 {
		f = 1
	}
	pw := int32(float64(w) * f)
	if pw > 0 {
		g.roundRect(x, y, pw, 6, 3, colAccent, 0, 0)
	}
	txt := fmt.Sprintf("%d / %d", a.progCur, a.progMax)
	g.text(txt, x, y+8, w, 16, 11, 500, colMuted, 1)
}

/* ---------------- 输入框文本 ---------------- */

func (a *App) inputText() string {
	switch a.mode {
	case "sec", "frame", "uniform":
		return a.modeVal
	default:
		return a.timeText
	}
}

func (a *App) setInputText(s string) {
	switch a.mode {
	case "sec", "frame", "uniform":
		a.modeVal = s
	default:
		a.timeText = s
	}
}

func (a *App) inputPlaceholder() string {
	switch a.mode {
	case "sec":
		return "例如 1"
	case "frame":
		return "例如 30"
	case "uniform":
		return "例如 10"
	default:
		return "例如 1, 3, 5"
	}
}

func (a *App) modeValue() float64 {
	switch a.mode {
	case "sec", "frame", "uniform":
		v, err := strconv.ParseFloat(strings.TrimSpace(a.modeVal), 64)
		if err != nil {
			return 0
		}
		return v
	default:
		return 0
	}
}

func (a *App) fpsValue() float64 {
	switch a.fpsSel {
	case 1:
		return 60
	case 2:
		return 24
	case 3:
		return 25
	default:
		return 30
	}
}

func (a *App) maxWValue() int {
	switch a.sizeSel {
	case 0:
		return 4096
	case 1:
		return 1920
	default:
		return 1280
	}
}

func (a *App) currentPlan() []float64 {
	if !a.ready {
		return nil
	}
	dur := a.info.Duration
	fps := a.info.FPS
	if fps <= 0 {
		fps = a.fpsValue()
	}
	var pts []float64
	if a.mode == "key" {
		a.mu.Lock()
		pts = append(pts, a.keyPts...)
		a.mu.Unlock()
	} else {
		pts = planFor(a.mode, a.modeValue(), a.timeText, dur, fps)
	}
	if a.rangeOn() {
		kept := pts[:0]
		for _, t := range pts {
			if a.inRange(t) {
				kept = append(kept, t)
			}
		}
		pts = kept
	}
	return pts
}

// inRange 判断时间点是否落在用户设定的区间里
func (a *App) inRange(t float64) bool {
	if a.rangeIn <= 0 && a.rangeOut <= 0 {
		return true
	}
	if t < a.rangeIn-0.0005 {
		return false
	}
	if a.rangeOut > a.rangeIn && t > a.rangeOut+0.0005 {
		return false
	}
	return true
}

// rangeOn 区间是否生效
func (a *App) rangeOn() bool {
	return a.rangeIn > 0 || a.rangeOut > 0
}

func (a *App) batchRunning() bool { return a.busy == "batch" }

// keyBox 关键帧模式的扫描状态卡
func (a *App) keyBox(g *gfx, x, y, w int32) {
	st := rect{x, y, x + w, y + 46}
	g.roundRect(st.Left, st.Top, st.w(), st.h(), 8, colSurface2, colLine, 1)

	a.mu.Lock()
	nk := len(a.keyPts)
	kerr := a.keyErr
	a.mu.Unlock()
	busy := atomic.LoadInt32(&a.keyBusy) == 1

	line1, line2 := "", ""
	var c1 uint32 = colText
	switch {
	case !a.ready:
		line1, line2 = "先选一个视频", "选完点这里开始扫关键帧"
	case busy:
		line1, line2 = "正在扫关键帧…", "只解 I 帧，比全片解码快很多"
		c1 = colAccent
	case kerr != "":
		line1, line2 = "扫不出关键帧", "这个文件可能没有索引，换全片解码试试"
	case nk > 0:
		line1 = fmt.Sprintf("关键帧 %d 个", nk)
		gap := 0.0
		if nk > 0 && a.info.Duration > 0 {
			gap = a.info.Duration / float64(nk)
		}
		line2 = fmt.Sprintf("平均间隔 %.2f 秒 · 只抽 I 帧", gap)
	default:
		line1, line2 = "还没扫描", "点一下这个模式就开始扫"
	}
	g.text(line1, st.Left+12, st.Top+6, st.w()-24, 18, 13, 700, c1, 0)
	g.text(line2, st.Left+12, st.Top+25, st.w()-24, 16, 11, 500, colMuted, 0)
}

// rangeBlock 时间区间：一条双滑块，绿 IN、橙 OUT，拖哪头画面就跟到哪
func (a *App) rangeBlock(g *gfx, x, y, w int32) {
	a.panelLabel(g, "时间区间", x, y, w-52)
	if a.rangeOn() {
		lw := g.textW("清空", 11, 500)
		rx := x + w - lw - 4
		a.addHit("range:clear", rect{rx - 6, y - 4, x + w, y + 18}, 1)
		g.text("清空", rx, y, lw+8, 18, 11, 500, colMuted, 0)
	}
	y += 20
	a.rangeSlider(g, x, y, w)
	y += 26

	inTxt, outTxt := "--:--.---", "--:--.---"
	inC, outC := uint32(colHint), uint32(colHint)
	if a.rangeIn > 0 {
		inTxt, inC = fmtTime(a.rangeIn), colRangeIn
	}
	if a.rangeOut > 0 {
		outTxt, outC = fmtTime(a.rangeOut), colRangeOut
	}
	g.text("IN "+inTxt, x, y+1, w/2, 16, 11, 600, inC, 0)
	g.text("OUT "+outTxt, x+w/2, y+1, w/2, 16, 11, 600, outC, 2)
}

// rangeSlider 滑轨本体：刻度 + 选中区间 + 两个可抓的柄
func (a *App) rangeSlider(g *gfx, x, y, w int32) {
	track := rect{x + 7, y + 9, x + w - 7, y + 17}
	a.rangeTrack = track
	if !a.ready || a.info.Duration <= 0 {
		// 没开视频就画个空轨，别留个洞
		g.roundRect(track.Left, track.Top, track.w(), 8, 4, colLine, 0, 0)
		g.text("选一个视频才能设区间", x, y+9, w, 16, 11, 500, colHint, 1)
		a.rangeTrack = rect{}
		return
	}
	// 空轨整条都能点，点完就近抓一个柄（挂在柄之前，后加的柄优先命中）
	a.addHit("range:track", rect{track.Left - 7, y, track.Right + 7, y + 26}, 1)

	for i := 1; i < 10; i++ {
		tx := track.Left + int32(float64(track.w())*float64(i)/10)
		g.fill(tx, y+4, 1, 4, colMuted)
	}
	g.roundRect(track.Left, track.Top, track.w(), 8, 4, colLine, 0, 0)

	fin, fout := a.rangeFrac()
	if fout > fin {
		l := track.Left + int32(float64(track.w()-1)*fin)
		r := track.Left + int32(float64(track.w()-1)*fout)
		if r > l {
			g.roundRect(l, track.Top, r-l, 8, 4, mix(colSurface2, colRangeIn, 0.42), 0, 0)
		}
	}
	a.rangeKnob(g, "range:in", track, fin, true)
	a.rangeKnob(g, "range:out", track, fout, false)
}

// rangeKnob 一个柄：12×18 的胶囊，中间两道纹，悬停/按下/拖动都会变色
func (a *App) rangeKnob(g *gfx, id string, track rect, f float64, isIn bool) {
	cx := track.Left + int32(float64(track.w()-1)*f)
	body := rect{cx - 6, track.Top - 5, cx + 6, track.Top + 13}
	// 命中区比按钮大一圈，鼠标不用像素级对准
	a.addHit(id, rect{body.Left - 5, body.Top - 3, body.Right + 5, body.Bottom + 5}, 2)

	col := uint32(colRangeOut)
	if isIn {
		col = colRangeIn
	}
	switch {
	case a.drag == id:
		col = mix(col, colWhite, 0.30)
	case a.press == id:
		col = mix(col, colWhite, 0.22)
	case a.hover == id:
		col = mix(col, colWhite, 0.14)
	}
	g.roundRect(body.Left, body.Top, body.w(), body.h(), 4, col, 0, 0)
	g.fill(cx-2, body.Top+4, 1, 7, mix(col, colBlack, 0.35))
	g.fill(cx+1, body.Top+4, 1, 7, mix(col, colBlack, 0.35))
}

// rangeFrac 两柄在轨道上的位置（0–1）：没设过就贴两头
func (a *App) rangeFrac() (float64, float64) {
	dur := a.info.Duration
	if dur <= 0 {
		return 0, 1
	}
	fin, fout := 0.0, 1.0
	if a.rangeIn > 0 {
		fin = a.rangeIn / dur
	}
	if a.rangeOut > 0 {
		fout = a.rangeOut / dur
	}
	if fin < 0 {
		fin = 0
	}
	if fin > 1 {
		fin = 1
	}
	if fout < 0 {
		fout = 0
	}
	if fout > 1 {
		fout = 1
	}
	return fin, fout
}

/* ---------------- 媒体信息 ---------------- */

// mediaBox 右上角的媒体信息卡。数据全部来自打开文件时那一次 ffmpeg -i，
// 不多跑进程；面板太矮放不下就整块不画，不去挤糊上面的控件。
func (a *App) mediaBox(g *gfx, x, y, w, maxY int32) {
	rows := a.mediaRows()
	if len(rows) == 0 {
		return
	}
	// 行高跟着可用高度收：窗口矮一点也要能塞下，别整块消失
	rowH := int32(18)
	head := int32(24)
	pad := int32(7)
	for rowH > 14 && y+head+int32(len(rows))*rowH+pad > maxY {
		rowH--
	}
	boxH := head + int32(len(rows))*rowH + pad
	if y+boxH > maxY || boxH < 36 {
		return
	}
	g.roundRect(x, y, w, boxH, 8, colSurface2, colLine, 1)
	g.fill(x+12, y+9, 3, 10, colAccent)
	g.text("媒体信息", x+20, y+6, w-32, 15, 11, 700, colText, 0)

	yy := y + head
	for _, r := range rows {
		g.text(r.label, x+12, yy, 40, rowH-1, 10, 500, colHint, 0)
		g.text(fitJoin(g, r.parts, w-64, 10), x+50, yy, w-62, rowH-1, 10, 500, colMuted2, 0)
		yy += rowH
	}
}

type mediaRow struct {
	label string
	parts []string
}

func (a *App) mediaRows() []mediaRow {
	inf := a.info
	codec := codecName(inf.Codec)
	if inf.Profile != "" && codec != "" {
		codec += " " + inf.Profile
	}
	res := fmt.Sprintf("%d×%d", inf.Width, inf.Height)
	rows := []mediaRow{
		{"文件", cutParts([]string{inf.Container, fmtSize(inf.Size), fmtDur(inf.Duration)})},
		{"视频", cutParts([]string{codec, res, inf.PixFmt})},
		{"码率", cutParts([]string{fpsText(inf.FPS), kbps(inf.VBitrate)})},
	}
	if inf.ACodec == "" {
		rows = append(rows, mediaRow{"音频", []string{"无音轨"}})
	} else {
		rows = append(rows, mediaRow{"音频", cutParts([]string{
			codecName(inf.ACodec), khz(inf.ASample), inf.AChannels, kbps(inf.ABitrate),
		})})
	}
	return rows
}

func cutParts(p []string) []string {
	out := p[:0]
	for _, s := range p {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// fitJoin 用 · 拼起来，超宽就从后往前丢，保证不裁字
func fitJoin(g *gfx, parts []string, w, size int32) string {
	s := ""
	for i, p := range parts {
		next := p
		if s != "" {
			next = s + " · " + p
		}
		if g.textW(next, size, 500) > w {
			if i == 0 {
				return p
			}
			return s
		}
		s = next
	}
	return s
}

func codecName(c string) string {
	switch strings.ToLower(c) {
	case "":
		return ""
	case "h264", "avc1":
		return "H.264"
	case "hevc", "h265", "hev1":
		return "H.265"
	case "av1":
		return "AV1"
	case "vp9":
		return "VP9"
	case "vp8":
		return "VP8"
	case "mpeg4":
		return "MPEG-4"
	case "prores":
		return "ProRes"
	case "aac":
		return "AAC"
	case "mp3":
		return "MP3"
	case "opus":
		return "Opus"
	case "ac3":
		return "AC-3"
	case "flac":
		return "FLAC"
	}
	return strings.ToUpper(c)
}

func fpsText(f float64) string {
	if f <= 0 {
		return ""
	}
	if f == float64(int64(f)) {
		return strconv.FormatInt(int64(f), 10) + " fps"
	}
	return strconv.FormatFloat(f, 'f', 3, 64) + " fps"
}

func kbps(v int) string {
	if v <= 0 {
		return ""
	}
	return strconv.Itoa(v) + " kb/s"
}

func khz(v int) string {
	if v <= 0 {
		return ""
	}
	if v%1000 == 0 {
		return strconv.Itoa(v/1000) + " kHz"
	}
	return strconv.Itoa(v) + " Hz"
}

func fmtSize(n int64) string {
	if n <= 0 {
		return ""
	}
	switch {
	case n >= 1<<30:
		return strconv.FormatFloat(float64(n)/(1<<30), 'f', 2, 64) + " GB"
	case n >= 1<<20:
		return strconv.FormatFloat(float64(n)/(1<<20), 'f', 1, 64) + " MB"
	case n >= 1<<10:
		return strconv.FormatFloat(float64(n)/(1<<10), 'f', 0, 64) + " KB"
	}
	return strconv.FormatInt(n, 10) + " B"
}

func fmtDur(d float64) string {
	if d <= 0 {
		return ""
	}
	m := int(d) / 60
	s := d - float64(m*60)
	if m > 0 {
		return fmt.Sprintf("%d 分 %04.1f 秒", m, s)
	}
	return fmt.Sprintf("%.1f 秒", s)
}
