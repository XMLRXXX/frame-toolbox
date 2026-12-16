//go:build windows

package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"unsafe"

	"tinytools/frame-toolbox/internal/ffmpeg"
)

// buildSheet 一次 ffmpeg 调用把整段视频抽成 10x6 的缩略图拼图，
// 拖动时间轴时按格子取图，做到零延迟。
func buildSheet(path string, info ffmpeg.Info) *sheetResult {
	return buildSheetFile(path, info, filepath.Join(dataDir(), "sheet.jpg"))
}

// buildSheetFile 同 buildSheet，但允许指定临时文件，工具箱预览和抽帧页各用各的，
// 切换页面时不会互相覆盖。
func buildSheetFile(path string, info ffmpeg.Info, tmp string) *sheetResult {
	exe, err := ffmpeg.Ensure()
	if err != nil || info.Duration <= 0 {
		return nil
	}
	cols, rows := 10, 6
	// 以前这里卡了 8fps：片子短于 7.5 秒就填不满 60 格，尾巴一片黑，
	// 而时间标签又按 60 格均分算，图和时间对不上。改成按片长算，只留 30fps 兜底。
	fps := float64(cols*rows) / info.Duration
	if fps > 30 {
		fps = 30
	}
	if fps < 0.005 {
		fps = 0.005
	}
	if tmp == "" {
		tmp = filepath.Join(dataDir(), "sheet.jpg")
	}
	_ = os.Remove(tmp)

	vf := "fps=" + strconv.FormatFloat(fps, 'f', 4, 64) + ",scale=240:-2,tile=" +
		strconv.Itoa(cols) + "x" + strconv.Itoa(rows)
	cmd := exec.Command(exe, "-hide_banner", "-loglevel", "error", "-nostdin",
		"-i", path, "-vf", vf, "-frames:v", "1", "-q:v", "4", "-y", tmp)
	ffmpeg.HideWindow(cmd)
	if err := cmd.Run(); err != nil {
		_ = os.Remove(tmp)
		return nil
	}
	raw, err := os.ReadFile(tmp)
	_ = os.Remove(tmp)
	if err != nil {
		return nil
	}
	bm := decodeToBitmap(raw)
	if bm == nil {
		return nil
	}
	return &sheetResult{bm: bm, n: countSheetCells(bm, cols, rows), fps: fps}
}

// countSheetCells 从最后一格往回数，数出拼图里真正有画面的格数。
// tile 滤镜填不满时补纯黑，取每格几个采样点判断，避免把"最后一帧刚好是黑场"当成空格。
func countSheetCells(bm *bitmap, cols, rows int) int32 {
	if bm == nil || bm.bits == 0 || cols <= 0 || rows <= 0 {
		return 0
	}
	px := unsafe.Slice((*uint32)(unsafe.Pointer(bm.bits)), int(bm.W)*int(bm.H))
	cw, chh := bm.W/int32(cols), bm.H/int32(rows)
	for i := cols*rows - 1; i >= 0; i-- {
		cx := int32(i%cols) * cw
		cy := int32(i/cols) * chh
		pts := [3][2]int32{{cw / 2, chh / 2}, {cw / 4, chh / 4}, {cw * 3 / 4, chh * 3 / 4}}
		for _, p := range pts {
			x, y := cx+p[0], cy+p[1]
			if x >= 0 && y >= 0 && x < bm.W && y < bm.H && px[y*bm.W+x]&0x00ffffff != 0 {
				return int32(i + 1)
			}
		}
	}
	return 0
}

// drawSheetCell 从拼图里取第 i 格，画到目标矩形（已算好等比位置）
func (a *App) drawSheetCell(g *gfx, dst rect, t float64) bool {
	return drawSheetCellAt(g, dst, a.sheet, a.sheetN, a.sheetFPS, t)
}

// drawSheetCellAt 通用版：工具箱预览用独立的一套拼图，不跟抽帧页抢字段。
func drawSheetCellAt(g *gfx, dst rect, sheet *bitmap, sheetN int32, sheetFPS float64, t float64) bool {
	if sheet == nil || sheet.W <= 0 || sheet.H <= 0 {
		return false
	}
	cols, rows := int32(10), int32(6)
	cw := sheet.W / cols
	ch := sheet.H / rows
	i := sheetIndexAt(t, sheetFPS, sheetN, int(cols), int(rows))
	cx := (i % cols) * cw
	cy := (i / cols) * ch

	sheet.blitPart(g.hdc, cx, cy, cw, ch, g.px(dst.Left), g.px(dst.Top), g.px(dst.w()), g.px(dst.h()))
	return true
}

// loadSync 同步打开视频并取首帧，只给 --shot 验证模式用
func (a *App) loadSync(path string) {
	info := ffmpeg.Probe(path)
	if !info.OK {
		logf("loadSync probe failed: %s", info.Err)
		return
	}
	a.path = path
	a.name = filepath.Base(path)
	a.info = info
	a.ready = true
	a.curAt = info.Duration * 0.35
	raw, err := ffmpeg.Frame(path, a.curAt, 1280, "jpg")
	if err == nil {
		a.curBmp = decodeToBitmap(raw)
	}
	// 同步建缩略图拼图，截图里能看到概览带
	if sr := buildSheet(path, info); sr != nil {
		a.sheet, a.sheetN, a.sheetFPS = sr.bm, sr.n, sr.fps
	}
	a.sheetOK = a.sheet != nil
	// 造一批样例帧，方便一次看清网格与勾选状态
	for i := 0; i < 8; i++ {
		t := info.Duration * float64(i+1) / 9.0
		r2, e := ffmpeg.Frame(path, t, a.maxWValue(), a.format)
		if e != nil {
			continue
		}
		if bm := decodeToBitmap(r2); bm != nil {
			a.frames = append(a.frames, &Frame{Time: t, Num: int(t*info.FPS) + 1, Img: bm, Raw: r2, Ext: a.format, Sel: i < 2})
		}
	}
	a.seqNum = len(a.frames)
}
