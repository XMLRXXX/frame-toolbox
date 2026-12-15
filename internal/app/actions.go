//go:build windows

package app

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	_ "golang.org/x/image/webp"

	"tinytools/frame-toolbox/internal/ffmpeg"
)

func planFor(mode string, val float64, times string, dur, fps float64) []float64 {
	return ffmpeg.BuildPlan(mode, val, times, dur, fps)
}

func decodeToBitmap(raw []byte) *bitmap {
	if len(raw) == 0 {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	return imageToBitmap(img)
}

/* ---------------- 打开视频 ---------------- */

func (a *App) openVideo(path string) {
	st, err := os.Stat(path)
	if err != nil || st.IsDir() {
		a.showToast("这个路径不是一个文件")
		return
	}
	a.showToast("正在读取视频信息…")
	info := ffmpeg.Probe(path)
	if !info.OK {
		messageBox("打不开这个视频", info.Err)
		return
	}
	a.path = path
	a.name = filepath.Base(path)
	a.info = info
	a.ready = true
	a.view = ""
	a.focus = ""
	a.drag = ""
	a.curAt = 0
	a.rangeIn = 0
	a.rangeOut = 0
	a.keyPts = nil
	a.keyFor = ""
	a.keyErr = ""
	a.wantT = 0
	for _, f := range a.frames {
		f.free()
	}
	a.frames = nil
	a.queue = nil
	a.tab = "frames"
	a.scroll = 0
	if a.sheet != nil {
		a.sheet.free()
		a.sheet = nil
	}
	a.sheetOK = false
	a.sheetN = 0
	a.sheetFPS = 0
	if a.curBmp != nil {
		a.curBmp.free()
		a.curBmp = nil
	}
	a.showToast(fmt.Sprintf("已打开 · %d×%d · %s", info.Width, info.Height, fmtTime(info.Duration)))
	a.seek(0)
	// 缩略图带异步生成
	select {
	case a.sheetCh <- path:
	default:
	}
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

/* ---------------- 单帧截取 ---------------- */

func (a *App) captureFrame() {
	if !a.ready {
		return
	}
	t := a.curAt
	a.showToast("正在截取…")
	go func() {
		raw, err := ffmpeg.Frame(a.path, t, a.maxWValue(), a.format)
		if err != nil {
			a.uiToast("截取失败：" + err.Error())
			return
		}
		bm := decodeToBitmap(raw)
		if bm == nil {
			a.uiToast("截取失败：图片解码失败")
			return
		}
		a.mu.Lock()
		a.seqNum++
		f := &Frame{Time: t, Num: int(t*a.info.FPS) + 1, Img: bm, Raw: raw, Ext: a.format, Sel: true}
		nf := make([]*Frame, len(a.frames), len(a.frames)+8)
		copy(nf, a.frames)
		nf = append(nf, f)
		a.frames = nf
		n := len(nf)
		a.mu.Unlock()
		a.uiToast(fmt.Sprintf("已截取第 %d 帧 · 共 %d 张", f.Num, n))
	}()
}

func (a *App) uiToast(s string) {
	a.toast = s
	a.toastAt = time.Now()
	pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

/* ---------------- 批量 ---------------- */

func (a *App) startBatch() {
	if a.mode == "key" && a.path != a.keyFor {
		a.ensureKeyframes()
		if atomic.LoadInt32(&a.keyBusy) == 1 {
			a.showToast("关键帧还在扫，扫完再点")
			return
		}
	}
	plan := a.currentPlan()
	if len(plan) == 0 {
		a.showToast("这个参数算不出任何帧，检查一下间隔")
		return
	}
	if len(plan) > 600 {
		if !askYesNo("帧数很多", fmt.Sprintf("这个参数会抽出 %d 张，可能要好几分钟。继续吗？", len(plan))) {
			return
		}
	}
	a.busy = "batch"
	a.stopping = false
	a.progCur = 0
	a.progMax = int32(len(plan))
	atomic.StoreInt32(&a.batchStop, 0)
	pInvalidateRect.Call(a.hwnd, 0, 0)

	path := a.path
	format := a.format
	maxW := a.maxWValue()
	fps := a.info.FPS
	go func() {
		for i, t := range plan {
			if atomic.LoadInt32(&a.batchStop) == 1 {
				break
			}
			raw, err := ffmpeg.Frame(path, t, maxW, format)
			if err == nil {
				if bm := decodeToBitmap(raw); bm != nil {
					a.mu.Lock()
					a.seqNum++
					nf := make([]*Frame, len(a.frames), len(a.frames)+8)
					copy(nf, a.frames)
					nf = append(nf, &Frame{
						Time: t, Num: int(t*fps) + 1, Img: bm, Raw: raw, Ext: format, Sel: true,
					})
					a.frames = nf
					a.mu.Unlock()
				}
			}
			atomic.StoreInt32(&a.progCur, int32(i+1))
			pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
			pInvalidateRect.Call(a.hwnd, 0, 0)
		}
		atomic.StoreInt32(&a.progCur, 0)
		atomic.StoreInt32(&a.batchDone, 1)
		pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
		pInvalidateRect.Call(a.hwnd, 0, 0)
	}()
}

func (a *App) cancelBatch() {
	if a.stopping {
		return
	}
	a.stopping = true
	atomic.StoreInt32(&a.batchStop, 1)
	a.showToast("正在停止…")
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

/* ---------------- 导出 ---------------- */

func (a *App) saveOne(f *Frame) {
	dir := a.pickFolder("选择保存这一帧的文件夹", "")
	if dir == "" {
		return
	}
	name := fmt.Sprintf("%s_%s.%s", fileBase(a.name), tsName(f.Time), f.Ext)
	dst := filepath.Join(dir, name)
	if err := os.WriteFile(dst, f.Raw, 0o644); err != nil {
		messageBox("保存失败", err.Error())
		return
	}
	a.showToast("已保存 " + name)
	revealPath(dst)
}

func (a *App) exportZip() {
	a.mu.Lock()
	var sel []*Frame
	for _, f := range a.frames {
		if f.Sel {
			sel = append(sel, f)
		}
	}
	a.mu.Unlock()
	if len(sel) == 0 {
		a.showToast("先勾选要导出的帧")
		return
	}
	dir := a.pickFolder(fmt.Sprintf("选择保存 ZIP 的文件夹（%d 张）", len(sel)), "")
	if dir == "" {
		return
	}
	name := fmt.Sprintf("%s_抽帧_%d张.zip", fileBase(a.name), len(sel))
	dst := filepath.Join(dir, name)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	used := map[string]int{}
	for _, f := range sel {
		fn := fmt.Sprintf("%s_%s.%s", fileBase(a.name), tsName(f.Time), f.Ext)
		if c, ok := used[fn]; ok {
			used[fn] = c + 1
			fn = fmt.Sprintf("%s_%s_%d.%s", fileBase(a.name), tsName(f.Time), c+1, f.Ext)
		} else {
			used[fn] = 1
		}
		w, err := zw.Create(fn)
		if err != nil {
			continue
		}
		_, _ = w.Write(f.Raw)
	}
	_ = zw.Close()
	if err := os.WriteFile(dst, buf.Bytes(), 0o644); err != nil {
		messageBox("导出失败", err.Error())
		return
	}
	a.showToast("已导出 " + name)
	revealPath(dst)
}

func tsName(t float64) string {
	ms := int(t*1000 + 0.5)
	h := ms / 3600000
	m := (ms % 3600000) / 60000
	s := (ms % 60000) / 1000
	f := ms % 1000
	if h > 0 {
		return fmt.Sprintf("%d-%02d-%02d-%03d", h, m, s, f)
	}
	return fmt.Sprintf("%02d-%02d-%03d", m, s, f)
}

func (a *App) deleteSelected() {
	kept := a.frames[:0]
	for _, f := range a.frames {
		if f.Sel {
			f.free()
			continue
		}
		kept = append(kept, f)
	}
	a.frames = kept
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

/* ---------------- 队列 ---------------- */

func (a *App) addToQueue(paths []string) {
	for _, p := range paths {
		a.queue = append(a.queue, &QueueItem{Path: p, Name: filepath.Base(p), State: "idle"})
	}
	a.tab = "queue"
	a.showToast(fmt.Sprintf("已加入队列，共 %d 个", len(a.queue)))
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func (a *App) runQueue() {
	if a.queueRun || len(a.queue) == 0 {
		return
	}
	a.queueRun = true
	atomic.StoreInt32(&a.queueStop, 0)
	plan := planFor(a.mode, a.modeValue(), a.timeText, 0, 0)
	_ = plan
	format := a.format
	maxW := a.maxWValue()
	mode := a.mode
	val := a.modeValue()
	times := a.timeText

	dir := a.pickFolder("选择队列结果存放的文件夹", "")
	if dir == "" {
		a.queueRun = false
		return
	}

	go func() {
		for _, q := range a.queue {
			if atomic.LoadInt32(&a.queueStop) == 1 {
				q.State = "idle"
				break
			}
			q.State = "run"
			pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
			pInvalidateRect.Call(a.hwnd, 0, 0)

			info := ffmpeg.Probe(q.Path)
			if !info.OK {
				q.State = "fail"
				q.Msg = "读不出视频"
				pInvalidateRect.Call(a.hwnd, 0, 0)
				continue
			}
			pts := ffmpeg.BuildPlan(mode, val, times, info.Duration, info.FPS)
			if len(pts) == 0 {
				q.State = "fail"
				q.Msg = "参数算不出帧"
				pInvalidateRect.Call(a.hwnd, 0, 0)
				continue
			}
			// 每个视频单独一个 zip
			var buf bytes.Buffer
			zw := zip.NewWriter(&buf)
			okCount := 0
			base := strings.TrimSuffix(q.Name, filepath.Ext(q.Name))
			for i, t := range pts {
				if atomic.LoadInt32(&a.queueStop) == 1 {
					break
				}
				raw, err := ffmpeg.Frame(q.Path, t, maxW, format)
				if err == nil {
					w, err := zw.Create(fmt.Sprintf("%s_%s.%s", base, tsName(t), format))
					if err == nil {
						_, _ = w.Write(raw)
						okCount++
					}
				}
				q.Count = int(float64(i+1) / float64(len(pts)) * 100)
				pInvalidateRect.Call(a.hwnd, 0, 0)
			}
			_ = zw.Close()
			if okCount == 0 {
				q.State = "fail"
				q.Msg = "一张都没取出来"
				pInvalidateRect.Call(a.hwnd, 0, 0)
				continue
			}
			out := filepath.Join(dir, fmt.Sprintf("%s_抽帧_%d张.zip", base, okCount))
			if err := os.WriteFile(out, buf.Bytes(), 0o644); err != nil {
				q.State = "fail"
				q.Msg = "写文件失败"
			} else {
				q.State = "done"
				q.Out = out
				q.Count = okCount
			}
			pInvalidateRect.Call(a.hwnd, 0, 0)
		}
		a.queueRun = false
		a.uiToast("队列处理结束")
	}()
}

/* ---------------- 调试截图 ---------------- */

func (a *App) saveShot() {
	if a.buf == nil {
		pPostQuitMessage.Call(0)
		return
	}
	img := bitmapToImage(a.buf)
	if img != nil {
		if f, err := os.Create(a.shotPath); err == nil {
			_ = png.Encode(f, img)
			_ = f.Close()
		}
	}
	logf("shot saved: %s", a.shotPath)
	pPostQuitMessage.Call(0)
}

/* ---------------- 关于 ---------------- */

func (a *App) showAbout() {
	msg := "FrameToolbox 本地工具箱  v" + appVersion + "\n\n" +
		"原生 Win32 版本，不依赖浏览器内核。\n" +
		"取帧由内置 ffmpeg 完成，任何格式都不用另装解码器。\n\n" +
		"快捷键：\n" +
		"  ← / →        前后一帧\n" +
		"  Shift + ←/→  前后一秒\n" +
		"  Home / End   跳到首尾\n" +
		"  C             截取当前帧\n\n" +
		"缓存目录：" + dataDir()
	messageBox("关于 FrameToolbox", msg)
}

/* ---------------- 关键帧 ---------------- */

// ensureKeyframes 懒加载当前视频的 I 帧时间表，只在切到关键帧模式时跑一次
func (a *App) ensureKeyframes() {
	if !a.ready || a.path == a.keyFor || a.path == "" {
		return
	}
	if atomic.LoadInt32(&a.keyBusy) == 1 {
		return
	}
	atomic.StoreInt32(&a.keyBusy, 1)
	a.mu.Lock()
	a.keyErr = ""
	a.mu.Unlock()

	path, start := a.path, a.info.Start
	pInvalidateRect.Call(a.hwnd, 0, 0)
	go func() {
		ts, err := ffmpeg.Keyframes(path, start)
		a.mu.Lock()
		if err != nil {
			a.keyErr = err.Error()
		} else {
			a.keyPts = ts
			a.keyFor = path
		}
		a.mu.Unlock()
		atomic.StoreInt32(&a.keyBusy, 0)
		pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
		pInvalidateRect.Call(a.hwnd, 0, 0)
	}()
}

/* ---------------- 直接导出到文件夹 ---------------- */

// exportFolder 把勾选的帧按"前缀_序号"写进用户选的文件夹。
// 先把文件夹选好（系统对话框，带「确定 / 取消」），默认落在视频同目录的 前缀_frames；
// 如果里面有同名文件，再问一次是覆盖还是跳过。
func (a *App) exportFolder() {
	if a.picking {
		return
	}
	a.mu.Lock()
	var sel []*Frame
	for _, f := range a.frames {
		if f.Sel {
			sel = append(sel, f)
		}
	}
	prefix := fileBase(a.name)
	videoDir := filepath.Dir(a.path)
	a.mu.Unlock()
	if len(sel) == 0 {
		a.showToast("先勾选要导出的帧")
		return
	}

	defDir := filepath.Join(videoDir, prefix+"_frames")
	initDir := videoDir
	if fi, err := os.Stat(defDir); err == nil && fi.IsDir() {
		initDir = defDir
	}
	a.picking = true
	dir := a.pickFolder(fmt.Sprintf("选择导出到的文件夹（共 %d 张）", len(sel)), initDir)
	a.picking = false
	if dir == "" {
		a.showToast("已取消导出")
		return
	}
	logf("exportFolder: dir=%s n=%d", dir, len(sel))

	width := 4
	if len(sel) >= 10000 {
		width = 5
	}
	names := make([]string, len(sel))
	exist, first := 0, ""
	for i, f := range sel {
		names[i] = fmt.Sprintf("%s_%0*d.%s", prefix, width, i+1, f.Ext)
		if _, err := os.Stat(filepath.Join(dir, names[i])); err == nil {
			exist++
			if first == "" {
				first = names[i]
			}
		}
	}
	overwrite := false
	if exist > 0 {
		more := fmt.Sprintf("（%s）", first)
		if exist > 1 {
			more = fmt.Sprintf("（%s 等）", first)
		}
		r := a.askYesNoCancel("已有同名文件", fmt.Sprintf(
			"目标文件夹里已有 %d 个同名文件%s。\n\n「是」覆盖这些文件\n「否」跳过同名，只写新文件\n「取消」不导出",
			exist, more))
		if r == idCancel {
			a.showToast("已取消导出")
			return
		}
		overwrite = r == idYes
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.showToast("导出失败：" + err.Error())
		return
	}
	a.showToast(fmt.Sprintf("正在写入 %d 张到 %s…", len(sel), filepath.Base(dir)))
	go func() {
		okN, skip, fail := 0, 0, 0
		for i, f := range sel {
			dst := filepath.Join(dir, names[i])
			if !overwrite {
				if _, err := os.Stat(dst); err == nil {
					skip++
					continue
				}
			}
			if err := os.WriteFile(dst, f.Raw, 0o644); err != nil {
				fail++
				continue
			}
			okN++
		}
		msg := fmt.Sprintf("已写入 %d 张到 %s", okN, filepath.Base(dir))
		if skip > 0 {
			msg += fmt.Sprintf("，跳过 %d 张同名", skip)
		}
		if fail > 0 {
			msg += fmt.Sprintf("，%d 张失败", fail)
		}
		a.uiToast(msg)
		// 真的写进去了才弹资源管理器；整批都跳过时只留一句提示，免得连点几下开出一排窗口
		if okN > 0 {
			revealPath(dir)
		}
	}()
}
