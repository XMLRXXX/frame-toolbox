//go:build windows

package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"tinytools/frame-toolbox/internal/ffmpeg"
)

/* ---------------- 工具页视频预览 ---------------- */

const (
	toolPreviewCacheMax = 12
	toolPreviewMaxW     = 1280
)

// toolPreview 单个工具页（非抽帧页）的视频预览状态。
// 大图帧放内存 LRU，缩略图拼图复用抽帧页的 10x6 拼图，拖动时先用格子顶着。
type toolPreview struct {
	path string
	gen  int

	loading  bool
	infoOK   bool
	hasVideo bool
	info     ffmpeg.Info
	err      string

	sheet    *bitmap
	sheetN   int32
	sheetFPS float64
	sheetOK  bool

	cache   map[int64]*bitmap
	order   []int64
	curKey  int64
	curAt   float64
	reqKey  int64
	pending bool
	lastAct time.Time
	moved   bool

	keyPts  []float64
	keyFor  string
	keyErr  string
	keyBusy bool

	// 绘制时记录的位置，供鼠标换算时间
	stage      rect
	film       rect
	rangeTrack rect
}

func (p *toolPreview) free() {
	if p == nil {
		return
	}
	if p.sheet != nil {
		p.sheet.free()
		p.sheet = nil
	}
	for k, bm := range p.cache {
		if bm != nil {
			bm.free()
		}
		delete(p.cache, k)
	}
	p.order = nil
	p.sheetOK = false
}

func (p *toolPreview) putCache(key int64, bm *bitmap) bool {
	if p == nil || bm == nil {
		return false
	}
	if p.cache == nil {
		p.cache = map[int64]*bitmap{}
	}
	if _, exists := p.cache[key]; exists {
		bm.free()
		return false
	}
	p.cache[key] = bm
	p.order = append(p.order, key)
	for len(p.order) > toolPreviewCacheMax {
		k := p.order[0]
		p.order = p.order[1:]
		if k == p.curKey {
			// 当前正在看的那帧不淘汰，挪到队尾
			p.order = append(p.order, k)
			continue
		}
		if old, ok := p.cache[k]; ok {
			if old != nil {
				old.free()
			}
			delete(p.cache, k)
		}
	}
	return true
}

func (p *toolPreview) hasCached(key int64) bool {
	if p == nil || p.cache == nil {
		return false
	}
	_, ok := p.cache[key]
	return ok
}

type tprevReq struct {
	kind string // load / frame
	gen  int
	path string
	t    float64
	maxW int
	tmp  string
}

type tprevMsg struct {
	kind   string // meta / poster / frame / sheet
	gen    int
	path   string
	t      float64
	key    int64
	raw    []byte
	err    error
	info   ffmpeg.Info
	infoOK bool
	sheet  *sheetResult
}

type tkeyReq struct {
	gen   int
	path  string
	start float64
}

type tkeyRes struct {
	gen  int
	path string
	pts  []float64
	err  error
}

func toolSupportsPreview(id string) bool {
	switch id {
	case "trim", "compress", "vconvert", "aextract", "tomp3":
		return true
	}
	return false
}

func isAudioExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	for _, e := range extAudio {
		if e == ext {
			return true
		}
	}
	return false
}

// fmtMediaMetaInfo 预览信息条：把分辨率 / 帧率 / 时长 / 编码 / 码率 / 大小拼成一行。
func fmtMediaMetaInfo(info ffmpeg.Info) string {
	if !info.OK {
		return ""
	}
	var parts []string
	if info.HasVideo {
		if info.Width > 0 && info.Height > 0 {
			parts = append(parts, fmt.Sprintf("%d×%d", info.Width, info.Height))
		}
		if info.FPS > 0 {
			parts = append(parts, fmt.Sprintf("%.1f fps", info.FPS))
		}
	} else if info.ACodec != "" {
		parts = append(parts, strings.ToUpper(info.ACodec))
		if info.AChannels != "" {
			parts = append(parts, info.AChannels)
		}
	}
	if info.Duration > 0 {
		parts = append(parts, pmDurShort(info.Duration))
	}
	if info.HasVideo && info.Codec != "" {
		parts = append(parts, strings.ToUpper(info.Codec))
	}
	br := info.VBitrate
	if br <= 0 && info.Size > 0 && info.Duration > 0 {
		br = int(float64(info.Size) * 8 / info.Duration / 1000)
	}
	if br > 0 {
		if br >= 1000 {
			parts = append(parts, fmt.Sprintf("%.1f Mbps", float64(br)/1000))
		} else {
			parts = append(parts, fmt.Sprintf("%d kbps", br))
		}
	}
	if info.Size > 0 {
		parts = append(parts, pmSizeShort(info.Size))
	}
	return strings.Join(parts, " · ")
}

/* ---------------- 后台线程 ---------------- */

func (a *App) toolPreviewWorker() {
	for req := range a.tprevCh {
		switch req.kind {
		case "load":
			info := ffmpeg.ProbeMedia(req.path)
			select {
			case a.tprevRes <- tprevMsg{kind: "meta", gen: req.gen, path: req.path, info: info, infoOK: info.OK}:
			default:
			}
			pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
			if !info.OK || !info.HasVideo || info.Duration <= 0 {
				continue
			}
			pt := previewPosterTime(info.Duration)
			raw, err := ffmpeg.Frame(req.path, pt, toolPreviewMaxW, "jpg")
			select {
			case a.tprevRes <- tprevMsg{kind: "poster", gen: req.gen, path: req.path, t: pt, key: frameCacheKey(pt), raw: raw, err: err}:
			default:
			}
			pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
			// 拼图单独开 goroutine：长视频生成 60 格拼图可能比较久，
			// 不能把后面排队的高清取帧请求堵住。
			go func(req tprevReq, info ffmpeg.Info) {
				sr := buildSheetFile(req.path, info, req.tmp)
				select {
				case a.tprevRes <- tprevMsg{kind: "sheet", gen: req.gen, path: req.path, sheet: sr}:
				default:
					if sr != nil && sr.bm != nil {
						sr.bm.free()
					}
				}
				pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
			}(req, info)
		case "frame":
			raw, err := ffmpeg.Frame(req.path, req.t, req.maxW, "jpg")
			select {
			case a.tprevRes <- tprevMsg{kind: "frame", gen: req.gen, path: req.path, t: req.t, key: frameCacheKey(req.t), raw: raw, err: err}:
			default:
			}
			pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
		}
	}
}

func (a *App) toolKeyWorker() {
	for req := range a.tkeyCh {
		pts, err := ffmpeg.Keyframes(req.path, req.start)
		select {
		case a.tkeyRes <- tkeyRes{gen: req.gen, path: req.path, pts: pts, err: err}:
		default:
		}
		pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
	}
}

/* ---------------- 生命周期 ---------------- */

func (a *App) newToolPreview(st *toolState) (*toolPreview, tprevReq) {
	a.tprevGen++
	p := &toolPreview{
		path:    st.files[0],
		gen:     a.tprevGen,
		loading: true,
		cache:   map[int64]*bitmap{},
		reqKey:  -1,
		curKey:  -1,
	}
	st.preview = p
	req := tprevReq{
		kind: "load",
		gen:  p.gen,
		path: p.path,
		tmp:  filepath.Join(dataDir(), fmt.Sprintf("tsheet-%d-%d.jpg", os.Getpid(), p.gen)),
	}
	return p, req
}

func (a *App) startToolPreview(st *toolState) {
	if st == nil || len(st.files) == 0 || !toolSupportsPreview(st.id) {
		return
	}
	if st.preview != nil {
		st.preview.free()
		st.preview = nil
	}
	_, req := a.newToolPreview(st)
	a.tprevCh <- req
}

func freeToolPreview(p *toolPreview) {
	if p != nil {
		p.free()
	}
}

func (a *App) dropToolPreview(st *toolState) {
	if st == nil {
		return
	}
	freeToolPreview(st.preview)
	st.preview = nil
}

func (a *App) resetToolPreview(st *toolState) {
	if st == nil {
		return
	}
	a.dropToolPreview(st)
	if len(st.files) > 0 && toolSupportsPreview(st.id) {
		a.startToolPreview(st)
	}
}

func (a *App) startToolKeyScan(st *toolState, p *toolPreview) {
	if st == nil || p == nil || st.id != "trim" || !p.hasVideo || p.keyBusy || p.keyFor == p.path {
		return
	}
	p.keyBusy = true
	p.keyErr = ""
	a.tkeyCh <- tkeyReq{gen: p.gen, path: p.path, start: p.info.Start}
}

// loadToolPreviewSync 同步加载预览，只给 --shot 自动截图验证用。
func (a *App) loadToolPreviewSync() {
	st := a.ts
	if st == nil || len(st.files) == 0 || !toolSupportsPreview(st.id) {
		return
	}
	a.dropToolPreview(st)
	p, _ := a.newToolPreview(st)
	p.loading = false
	info := ffmpeg.ProbeMedia(p.path)
	p.info = info
	p.infoOK = info.OK
	p.hasVideo = info.OK && info.HasVideo
	if !info.OK {
		p.err = nz(info.Err, "读不出这个文件")
		return
	}
	if !p.hasVideo {
		return
	}
	t := previewPosterTime(info.Duration)
	if raw, err := ffmpeg.Frame(p.path, t, toolPreviewMaxW, "jpg"); err == nil {
		if bm := decodeToBitmap(raw); bm != nil {
			key := frameCacheKey(t)
			p.putCache(key, bm)
			p.curAt = t
			p.curKey = key
		}
	}
	if sr := buildSheetFile(p.path, info, filepath.Join(dataDir(), fmt.Sprintf("tsheet-shot-%d.jpg", os.Getpid()))); sr != nil {
		p.sheet, p.sheetN, p.sheetFPS = sr.bm, sr.n, sr.fps
		p.sheetOK = p.sheet != nil
	}
	if st.id == "trim" {
		if pts, err := ffmpeg.Keyframes(p.path, info.Start); err == nil {
			p.keyPts = pts
			p.keyFor = p.path
		}
	}
}

/* ---------------- UI 线程处理后台结果 ---------------- */

func (a *App) applyToolPrevMsg(m tprevMsg) {
	st := a.ts
	if st == nil || st.preview == nil || a.view != "tool" {
		if m.sheet != nil && m.sheet.bm != nil {
			m.sheet.bm.free()
		}
		return
	}
	p := st.preview
	if m.gen != p.gen || m.path != p.path {
		if m.sheet != nil && m.sheet.bm != nil {
			m.sheet.bm.free()
		}
		return
	}
	switch m.kind {
	case "meta":
		p.loading = false
		p.infoOK = m.infoOK
		p.info = m.info
		p.hasVideo = m.infoOK && m.info.HasVideo
		if !m.infoOK {
			p.err = nz(m.info.Err, "读不出这个文件")
		} else {
			p.err = ""
			if p.hasVideo && st.id == "trim" {
				a.startToolKeyScan(st, p)
			}
		}
	case "poster":
		if m.err == nil && len(m.raw) > 0 && !p.moved {
			if bm := decodeToBitmap(m.raw); bm != nil {
				p.curKey = m.key
				p.curAt = m.t
				p.putCache(m.key, bm)
			}
		}
	case "frame":
		if m.err != nil || len(m.raw) == 0 {
			if p.reqKey == m.key {
				p.reqKey = -1
			}
			return
		}
		if bm := decodeToBitmap(m.raw); bm != nil {
			p.putCache(m.key, bm)
		}
	case "sheet":
		if p.sheet != nil {
			p.sheet.free()
			p.sheet = nil
		}
		if m.sheet != nil && m.sheet.bm != nil {
			p.sheet = m.sheet.bm
			p.sheetN = m.sheet.n
			p.sheetFPS = m.sheet.fps
			p.sheetOK = true
		} else {
			p.sheetOK = false
		}
	}
}

func (a *App) applyToolKeyRes(r tkeyRes) {
	st := a.ts
	if st == nil || st.preview == nil {
		return
	}
	p := st.preview
	if r.gen != p.gen || r.path != p.path {
		return
	}
	p.keyBusy = false
	if r.err != nil {
		p.keyErr = r.err.Error()
		return
	}
	p.keyPts = r.pts
	p.keyFor = r.path
	p.keyErr = ""
}

/* ---------------- 预览取帧调度 ---------------- */

// toolPreviewSeekTo 选中某个时间点：先刷新画面占位，70ms 防抖后取高清帧。
func (a *App) toolPreviewSeekTo(st *toolState, t float64) {
	if st == nil || st.preview == nil {
		return
	}
	p := st.preview
	if !p.hasVideo || p.info.Duration <= 0 {
		return
	}
	t = previewClampTime(t, p.info.Duration)
	p.moved = true
	p.curAt = t
	p.curKey = frameCacheKey(t)
	if p.hasCached(p.curKey) {
		p.pending = false
		pInvalidateRect.Call(a.hwnd, 0, 0)
		return
	}
	p.pending = true
	p.lastAct = time.Now()
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

// toolPreviewFlush 立刻发出当前时间点的取帧请求（松手时用）。
func (a *App) toolPreviewFlush(st *toolState) {
	if st == nil || st.preview == nil {
		return
	}
	p := st.preview
	if !p.hasVideo || p.info.Duration <= 0 {
		return
	}
	p.pending = false
	key := p.curKey
	if p.hasCached(key) {
		return
	}
	if p.reqKey == key {
		return
	}
	p.reqKey = key
	a.tprevCh <- tprevReq{
		kind: "frame",
		gen:  p.gen,
		path: p.path,
		t:    p.curAt,
		maxW: toolPreviewMaxW,
	}
}

func (a *App) toolPreviewDebounce() {
	if a.view != "tool" || a.ts == nil || a.ts.preview == nil {
		return
	}
	p := a.ts.preview
	if p.pending && time.Since(p.lastAct) >= 70*time.Millisecond {
		a.toolPreviewFlush(a.ts)
	}
}

/* ---------------- 鼠标交互 ---------------- */

// filmFrac 把鼠标 x 换算成 0..1（与胶片条/播放头同一套内缩系数）。
func (p *toolPreview) filmFrac(x int32) float64 {
	if p == nil || p.film.w() <= 8 {
		return 0
	}
	f := float64(x-(p.film.Left+2)) / float64(p.film.w()-4)
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	return f
}

func (p *toolPreview) filmX(t, dur float64) int32 {
	if p == nil || dur <= 0 {
		return p.film.Left + 2
	}
	f := t / dur
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	return p.film.Left + 2 + int32(f*float64(p.film.w()-4))
}

func (p *toolPreview) rangeFrac(x int32) float64 {
	if p == nil || p.rangeTrack.w() <= 1 {
		return 0
	}
	f := float64(x-p.rangeTrack.Left) / float64(p.rangeTrack.w()-1)
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	return f
}

func (a *App) toolScrubTo(x int32) {
	st := a.ts
	if st == nil || st.preview == nil {
		return
	}
	p := st.preview
	if !p.hasVideo || p.info.Duration <= 0 {
		return
	}
	t := p.filmFrac(x) * p.info.Duration
	a.toolPreviewSeekTo(st, t)
}

func (a *App) toolRangeDragTo(id string, x int32) {
	st := a.ts
	if st == nil || st.preview == nil {
		return
	}
	p := st.preview
	dur := p.info.Duration
	if !p.hasVideo || dur <= 0 || p.rangeTrack.w() <= 1 {
		return
	}
	t := p.rangeFrac(x) * dur
	step := 1.0 / p.info.FPS
	if p.info.FPS <= 0 || step <= 0 || step > 1 {
		step = 0.04
	}
	if step > dur {
		step = dur
	}
	start, end := trimRangeUI(st.texts["ta"], st.texts["tb"], dur)
	if id == "t:r:in" {
		if t > end-step {
			t = end - step
		}
		if t < 0 {
			t = 0
			st.texts["tb"] = ffmpeg.FmtClock(step)
		}
		st.texts["ta"] = ffmpeg.FmtClock(t)
	} else {
		if t < start+step {
			t = start + step
		}
		if t > dur {
			t = dur
			st.texts["ta"] = ffmpeg.FmtClock(dur - step)
		}
		st.texts["tb"] = ffmpeg.FmtClock(t)
	}
	st.done = false
	st.errMsg = ""
	a.toolPreviewSeekTo(st, t)
}

// toolTrimMark 按当前预览画面设置起点/终点（右侧「设为起点/终点」按钮与 I/O 键共用）。
func (a *App) toolTrimMark(st *toolState, which string) {
	if st == nil || st.preview == nil || st.id != "trim" {
		return
	}
	p := st.preview
	if !p.hasVideo || p.info.Duration <= 0 {
		return
	}
	cur := p.curAt
	if which == "in" {
		if p.info.Duration-cur < 0.05 {
			a.showToast("离结尾太近，起点至少比结尾早 0.05 秒")
			return
		}
		if v, ok := ffmpeg.ParseClock(st.texts["tb"]); ok && v <= cur+0.001 {
			st.texts["tb"] = ""
		}
		st.texts["ta"] = ffmpeg.FmtClock(cur)
		a.showToast("起点 = " + pmDurShort(cur))
	} else {
		if cur < 0.05 {
			a.showToast("当前位置太靠前，终点必须大于起点")
			return
		}
		if v, ok := ffmpeg.ParseClock(st.texts["ta"]); ok && cur <= v+0.001 {
			a.showToast("终点必须大于起点")
			return
		}
		st.texts["tb"] = ffmpeg.FmtClock(cur)
		a.showToast("终点 = " + pmDurShort(cur))
	}
	st.done = false
	st.errMsg = ""
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

// onToolPreviewKey 工具页预览的键盘操作：←/→ 逐帧，Shift+←/→ 1 秒，Home/End 首尾，I/O 设起止。
func (a *App) onToolPreviewKey(vk int32) bool {
	st := a.ts
	if st == nil || st.preview == nil {
		return false
	}
	p := st.preview
	if !p.hasVideo || p.info.Duration <= 0 {
		return false
	}
	step := 1.0 / p.info.FPS
	if p.info.FPS <= 0 || step <= 0 || step > 1 {
		step = 0.04
	}
	if shiftDown() {
		step = 1
	}
	switch vk {
	case vkLeft:
		a.toolPreviewSeekTo(st, p.curAt-step)
		return true
	case vkRight:
		a.toolPreviewSeekTo(st, p.curAt+step)
		return true
	case vkHome:
		a.toolPreviewSeekTo(st, 0)
		return true
	case vkEnd:
		a.toolPreviewSeekTo(st, p.info.Duration-step)
		return true
	case 0x49: // I
		if st.id == "trim" {
			a.toolTrimMark(st, "in")
			return true
		}
	case 0x4F: // O
		if st.id == "trim" {
			a.toolTrimMark(st, "out")
			return true
		}
	}
	return false
}

/* ---------------- 绘制：单文件预览版 ---------------- */

func (a *App) drawToolSinglePreview(g *gfx, st *toolState, sp *toolSpec, body rect) {
	p := st.preview
	f := st.files[0]
	tile := rect{body.Left, body.Top, body.Right, body.Top + 88}
	if tile.Bottom > body.Bottom {
		tile.Bottom = body.Bottom
	}
	g.roundRect(tile.Left, tile.Top, tile.w(), tile.h(), 12, colCard, colLine, 1)

	g.roundRect(tile.Left+14, tile.Top+16, 40, 40, 10, colSurface2, colLine, 1)
	ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(f), "."))
	if len(ext) > 4 {
		ext = ext[:4]
	}
	if ext == "" {
		ext = "FILE"
	}
	g.text(ext, tile.Left+14, tile.Top+16, 40, 40, 10, 700, colAccent, 1)

	meta := st.meta
	if p.infoOK {
		if mm := fmtMediaMetaInfo(p.info); mm != "" {
			meta = mm
		}
	}
	g.text(filepath.Base(f), tile.Left+66, tile.Top+10, tile.w()-76, 22, 14, 700, colText, 0)
	a.addTipHit(g, "tip:pv:name", rect{tile.Left + 66, tile.Top + 10, tile.Left + 66 + tile.w() - 76, tile.Top + 32}, filepath.Base(f), 14, 700)
	g.text(meta, tile.Left+66, tile.Top+33, tile.w()-76, 18, 12, 500, colMuted, 0)
	g.text(filepath.Dir(f), tile.Left+66, tile.Top+55, tile.w()-76, 16, 11, 500, colHint, 0)
	a.addTipHit(g, "tip:pv:dir", rect{tile.Left + 66, tile.Top + 55, tile.Left + 66 + tile.w() - 76, tile.Top + 71}, filepath.Dir(f), 11, 500)

	audioOnly := (!p.loading && p.infoOK && !p.hasVideo) || (p.loading && isAudioExt(f))
	if audioOnly {
		a.drawToolAudioPlaceholder(g, st, p, body, tile.Bottom+12)
		return
	}

	panel := rect{body.Left, tile.Bottom + 12, body.Right, body.Bottom}
	if panel.h() < 170 {
		return
	}
	trim := st.id == "trim"
	blockH := int32(74)
	if trim {
		blockH = 102
	}
	stage := rect{panel.Left, panel.Top, panel.Right, panel.Bottom - blockH}
	if stage.h() < 120 {
		stage.Bottom = stage.Top + 120
	}
	p.stage = stage
	a.drawToolPreviewStage(g, st, p, sp, stage)

	film := rect{panel.Left + 8, stage.Bottom + 8, panel.Right - 8, stage.Bottom + 8 + 40}
	if trim {
		film.Top -= 2
		film.Bottom -= 2
	}
	p.film = film
	a.drawToolFilmstrip(g, st, p, film)

	if trim {
		track := rect{panel.Left + 16, film.Bottom + 10, panel.Right - 16, film.Bottom + 10 + 22}
		p.rangeTrack = track
		a.drawToolTrimTrack(g, st, p, track)
	} else {
		ly := film.Bottom + 4
		if p.info.Duration > 0 {
			g.text(pmDurShort(p.curAt), film.Left, ly, 110, 18, 10, 500, colHint, 0)
			g.text("点击或拖动缩略图切换画面 · 左右键逐帧", film.Left, ly, film.w(), 18, 10, 500, colHint, 1)
			g.text(pmDurShort(p.info.Duration), film.Right-110, ly, 110, 18, 10, 500, colHint, 2)
		}
	}
}

func (a *App) drawToolAudioPlaceholder(g *gfx, st *toolState, p *toolPreview, body rect, y int32) {
	h := int32(108)
	card := rect{body.Left, y, body.Right, y + h}
	if card.Bottom > body.Bottom {
		card.Bottom = body.Bottom
	}
	g.roundRect(card.Left, card.Top, card.w(), card.h(), 12, colCard, colLine, 1)
	g.roundRect(card.Left+18, card.Top+22, 48, 48, 12, colSurface2, colLine, 1)
	g.text("♪", card.Left+18, card.Top+22, 48, 48, 22, 700, colAccent, 1)
	title := "纯音频文件 · 没有视频画面"
	if p.err != "" {
		title = "读不出这个文件"
	}
	g.text(title, card.Left+82, card.Top+22, card.w()-96, 24, 14, 700, colText, 0)
	sub := "可以直接在右侧选择输出格式后开始处理，预览只读媒体信息，不播放声音"
	if p.err != "" {
		sub = p.err
	}
	g.text(sub, card.Left+82, card.Top+50, card.w()-96, 18, 11, 500, colMuted, 0)

	ty := card.Bottom + 20
	if body.Bottom > ty+20 {
		g.circle(body.Left+6, ty+9, 3, colAccent)
		g.text(toolTip(st.id), body.Left+16, ty, body.w()-16, 18, 12, 500, colHint, 0)
	}
}

func (a *App) drawToolPreviewStage(g *gfx, st *toolState, p *toolPreview, sp *toolSpec, stage rect) {
	g.roundRect(stage.Left, stage.Top, stage.w(), stage.h(), 12, colBlack, colLine, 1)
	box := rect{stage.Left + 3, stage.Top + 3, stage.Right - 3, stage.Bottom - 3}

	if !p.hasVideo || p.info.Duration <= 0 {
		msg := "正在读取画面…"
		if !p.loading {
			if p.err != "" {
				msg = "读不出画面：" + p.err
			} else {
				msg = "正在读取画面…"
			}
		}
		g.text(msg, box.Left+16, box.Top, box.w()-32, box.h(), 13, 500, colMuted, 1)
		return
	}

	if bm := p.cache[p.curKey]; bm != nil && bm.W > 0 && bm.H > 0 {
		dst := fitRect(box, bm.W, bm.H)
		g.fill(dst.Left, dst.Top, dst.w(), dst.h(), colBlack)
		bm.blit(g.hdc, g.px(dst.Left), g.px(dst.Top), g.px(dst.w()), g.px(dst.h()))
	} else if p.sheetOK && p.sheet != nil && p.sheet.W > 0 {
		cw, ch := p.sheet.W/10, p.sheet.H/6
		dst := fitRect(box, cw, ch)
		g.fill(dst.Left, dst.Top, dst.w(), dst.h(), colBlack)
		drawSheetCellAt(g, dst, p.sheet, p.sheetN, p.sheetFPS, p.curAt)
	} else {
		g.text("正在读取画面…", box.Left, box.Top, box.w(), box.h(), 13, 500, colMuted, 1)
	}

	// 左下：当前时间 + 帧号 + 总时长
	label := pmDurShort(p.curAt)
	if p.info.FPS > 0 {
		label += fmt.Sprintf(" · 第 %d 帧", int(p.curAt*p.info.FPS)+1)
	}
	label += " / " + pmDurShort(p.info.Duration)
	tw := g.textW(label, 11, 500) + 22
	bx, by := stage.Left+14, stage.Bottom-14-24
	g.roundRect(bx, by, tw, 24, 12, colBlack, colLine, 1)
	g.text(label, bx, by, tw, 24, 11, 500, colWhite, 1)

	// 左上：裁剪模式提示
	if st.id == "trim" {
		modeLabel := "无损复制 · 按关键帧切"
		if st.optVal("trim", "mode") == "re" {
			modeLabel = "精确重编码 · 逐帧切"
		}
		mw := g.textW(modeLabel, 11, 600) + 20
		g.roundRect(stage.Left+14, stage.Top+14, mw, 24, 12, colBlack, colLine, 1)
		g.text(modeLabel, stage.Left+14, stage.Top+14, mw, 24, 11, 600, colWhite, 1)
	}

	// 右上：工具参数提示
	if badge := toolPreviewBadge(st, p); badge != "" {
		bw := g.textW(badge, 11, 600) + 20
		bxx := stage.Right - 14 - bw
		g.roundRect(bxx, stage.Top+14, bw, 24, 12, colBlack, colLine, 1)
		g.text(badge, bxx, stage.Top+14, bw, 24, 11, 600, colAccent, 1)
	}
}

func toolPreviewBadge(st *toolState, p *toolPreview) string {
	if st == nil || p == nil || !p.hasVideo {
		return ""
	}
	switch st.id {
	case "trim":
		if p.info.Duration <= 0 {
			return ""
		}
		start, end := trimRangeUI(st.texts["ta"], st.texts["tb"], p.info.Duration)
		span := end - start
		if span < 0 {
			span = 0
		}
		if span < 60 {
			return fmt.Sprintf("选区 %.1f 秒", span)
		}
		return "选区 " + pmDurShort(span)
	case "compress":
		res, _ := strconv.Atoi(st.optVal("compress", "res"))
		w, h := compressOutSize(p.info.Width, p.info.Height, res)
		if w > 0 && h > 0 {
			if res > 0 && p.info.Height <= res {
				return fmt.Sprintf("输出 %d×%d（不放大）", w, h)
			}
			return fmt.Sprintf("输出 %d×%d", w, h)
		}
	case "vconvert":
		return "目标 " + strings.ToUpper(st.optVal("vconvert", "target"))
	case "aextract":
		mode := st.optVal("aextract", "out")
		if mode == "copy" {
			return "原样复制音轨"
		}
		return "输出 " + strings.ToUpper(mode)
	case "tomp3":
		return "MP3 · " + st.optVal("tomp3", "kbps") + " kbps"
	}
	return ""
}

func (a *App) drawToolFilmstrip(g *gfx, st *toolState, p *toolPreview, film rect) {
	a.addHit("t:film", film, 1)
	bord := uint32(colLine)
	if a.hover == "t:film" || a.drag == "tfilm" {
		bord = colAccent
	}
	g.roundRect(film.Left, film.Top, film.w(), film.h(), 8, colCard, bord, 1)
	const n = 12
	if film.w() > 24 && p.hasVideo && p.info.Duration > 0 {
		innerL, innerT, innerR, innerB := film.Left+2, film.Top+2, film.Right-2, film.Bottom-2
		gap := int32(3)
		tw := (innerR - innerL - gap*(n-1)) / n
		if tw > 2 {
			for i := 0; i < n; i++ {
				x := innerL + int32(i)*(tw+gap)
				slot := rect{x, innerT, x + tw, innerB}
				g.fill(slot.Left, slot.Top, slot.w(), slot.h(), colBlack)
				if p.sheetOK && p.sheet != nil && p.sheet.W > 0 && p.sheet.H > 0 {
					cw, ch := p.sheet.W/10, p.sheet.H/6
					t := p.info.Duration * (float64(i) + 0.5) / float64(n)
					idx := sheetIndexAt(t, p.sheetFPS, p.sheetN, 10, 6)
					sx, sy := (idx%10)*cw, (idx/10)*ch
					dst := fitRect(slot, cw, ch)
					g.fill(dst.Left, dst.Top, dst.w(), dst.h(), colBlack)
					p.sheet.blitPart(g.hdc, sx, sy, cw, ch, g.px(dst.Left), g.px(dst.Top), g.px(dst.w()), g.px(dst.h()))
				} else {
					g.fill(slot.Left, slot.Top, slot.w(), slot.h(), colSurface2)
				}
			}
		}
		// 播放头
		px := p.filmX(p.curAt, p.info.Duration)
		g.fill(px-1, film.Top-1, 2, film.h()+2, colAccent)
		g.circle(px, film.Top+2, 6, colBlack)
		g.circle(px, film.Top+2, 4, colAccent)
	}
}

func (a *App) drawToolTrimTrack(g *gfx, st *toolState, p *toolPreview, track rect) {
	cy := track.Top + track.h()/2
	bar := rect{track.Left, cy - 3, track.Right, cy + 3}
	g.roundRect(bar.Left, bar.Top, bar.w(), bar.h(), 3, colLine, 0, 0)

	dur := p.info.Duration
	start, end := trimRangeUI(st.texts["ta"], st.texts["tb"], dur)
	var inF, outF float64
	if dur > 0 {
		inF = clampDur(start, dur) / dur
		outF = clampDur(end, dur) / dur
	}
	inX := track.Left + int32(inF*float64(track.w()-1))
	outX := track.Left + int32(outF*float64(track.w()-1))

	// 关键帧刻度：只在无损复制模式显示，位置对准时间轴
	if st.optVal("trim", "mode") == "copy" && p.keyFor == p.path && len(p.keyPts) > 0 && dur > 0 {
		maxTicks := 240
		step := 1
		if len(p.keyPts) > maxTicks {
			step = (len(p.keyPts) + maxTicks - 1) / maxTicks
		}
		for i := 0; i < len(p.keyPts); i += step {
			f := p.keyPts[i] / dur
			if f < 0 || f > 1 {
				continue
			}
			x := track.Left + int32(f*float64(track.w()-1))
			c := uint32(colAccent)
			if p.keyPts[i] >= start-0.001 && p.keyPts[i] <= end+0.001 {
				c = colAccent
			}
			g.fill(x, track.Top, 1, 5, c)
		}
	}

	selW := outX - inX
	if selW < 2 {
		selW = 2
	}
	g.roundRect(inX, bar.Top, selW, bar.h(), 3, mix(colAccent, colRangeIn, 0.55), 0, 0)

	drawHandle := func(x int32, fill uint32, id string) {
		if a.hover == id || a.drag == id {
			g.circle(x, cy, 11, mix(fill, colWhite, 0.35))
		}
		g.circle(x, cy, 9, colBg)
		g.circle(x, cy, 7, fill)
		g.circle(x, cy, 2, colWhite)
	}
	drawHandle(inX, colRangeIn, "t:r:in")
	drawHandle(outX, colRangeOut, "t:r:out")
	a.addHit("t:r:in", rect{inX - 12, cy - 14, inX + 12, cy + 14}, 1)
	a.addHit("t:r:out", rect{outX - 12, cy - 14, outX + 12, cy + 14}, 1)

	ly := track.Bottom + 2
	leftLab := "起 " + pmDurShort(start)
	rightLab := "止 " + pmDurShort(end)
	center := "时长 " + pmDurShort(end-start)
	if st.optVal("trim", "mode") == "copy" {
		if p.keyBusy {
			center += " · 扫描关键帧…"
		} else if p.keyFor == p.path && len(p.keyPts) > 0 {
			center += fmt.Sprintf(" · %d 个关键帧", len(p.keyPts))
		}
	}
	g.text(leftLab, track.Left, ly, 150, 18, 10, 600, colRangeIn, 0)
	g.text(center, track.Left, ly, track.w(), 18, 10, 500, colText, 1)
	g.text(rightLab, track.Right-150, ly, 150, 18, 10, 600, colRangeOut, 2)
}
