//go:build windows

package app

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "image/gif"

	_ "golang.org/x/image/webp"

	"tinytools/frame-toolbox/internal/doc"
	"tinytools/frame-toolbox/internal/ffmpeg"
	"tinytools/frame-toolbox/internal/pdfbin"
)

/* ---------------- 小工具 ---------------- */

func humanSize(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.2f GB", float64(n)/float64(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/float64(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KB", float64(n)/1024)
	}
	return fmt.Sprintf("%d B", n)
}

func nz(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

// uniquePath 目标已存在时自动加 _2、_3…（文件和文件夹都适用）
func uniquePath(p string) string {
	if _, err := os.Stat(p); err != nil {
		return p
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 2; i < 1000; i++ {
		q := fmt.Sprintf("%s_%d%s", base, i, ext)
		if _, err := os.Stat(q); err != nil {
			return q
		}
	}
	return fmt.Sprintf("%s_new%s", base, ext)
}

func statSize(p string) int64 {
	if fi, err := os.Stat(p); err == nil {
		return fi.Size()
	}
	return 0
}

/* ---------------- 输出路径预测（UI 线程判冲突用） ---------------- */

func planOutPath(id string, files []string, opts map[string]string) (string, bool) {
	if len(files) == 0 {
		return "", false
	}
	base := fileBase(files[0])
	dir := filepath.Dir(files[0])
	switch id {
	case "trim":
		return filepath.Join(dir, base+"_cut.mp4"), true
	case "compress":
		return filepath.Join(dir, base+"_small.mp4"), true
	case "vconvert":
		return filepath.Join(dir, base+"_conv."+opts["target"]), true
	case "vmerge":
		return filepath.Join(dir, base+"_merged.mp4"), true
	case "aextract":
		mode := opts["out"]
		if mode != "copy" {
			return filepath.Join(dir, base+"_audio."+mode), true
		}
		if info := ffmpeg.ProbeMedia(files[0]); info.OK {
			return filepath.Join(dir, base+"_audio."+ffmpeg.AudioCopyExt(info.ACodec)), true
		}
	case "tomp3":
		return filepath.Join(dir, base+"_audio.mp3"), true
	case "amerge":
		first := ffmpeg.ProbeMedia(files[0])
		if first.OK && first.HasAudio {
			same := true
			for _, f := range files[1:] {
				pi := ffmpeg.ProbeMedia(f)
				if !pi.OK || pi.ACodec != first.ACodec {
					same = false
					break
				}
			}
			if same {
				return filepath.Join(dir, base+"_merged."+ffmpeg.AudioCopyExt(first.ACodec)), true
			}
			return filepath.Join(dir, base+"_merged."+opts["out"]), true
		}
	case "aconvert":
		return filepath.Join(dir, base+"_conv."+opts["target"]), true
	case "img2pdf":
		return filepath.Join(dir, base+".pdf"), true
	case "pdfmg":
		switch opts["mode"] {
		case "merge":
			return filepath.Join(dir, base+"_merged.pdf"), true
		case "remove":
			return filepath.Join(dir, base+"_removed.pdf"), true
		}
	}
	return "", false
}

/* ---------------- 开始 / 取消 ---------------- */

func (a *App) startTool() {
	st := a.ts
	if st == nil || st.running {
		return
	}
	st.errMsg = ""
	st.done = false
	st.outFile, st.outDir = "", ""
	// 校验
	if len(st.files) == 0 {
		st.errMsg = "请先选择文件"
		pInvalidateRect.Call(a.hwnd, 0, 0)
		return
	}
	sp := specOf(st.id)
	if st.id == "vmerge" || st.id == "amerge" {
		if len(st.files) < 2 {
			st.errMsg = "至少需要 2 个文件才能合并"
			pInvalidateRect.Call(a.hwnd, 0, 0)
			return
		}
	}
	if st.id == "pdfmg" {
		mode := st.optVal(st.id, "mode")
		if mode == "extract" || mode == "remove" {
			if len(st.files) != 1 {
				st.errMsg = "当前操作只处理一个 PDF，请只保留 1 个文件"
				pInvalidateRect.Call(a.hwnd, 0, 0)
				return
			}
			if !strings.EqualFold(filepath.Ext(st.files[0]), ".pdf") {
				st.errMsg = "当前操作需要选择一个 PDF 文件"
				pInvalidateRect.Call(a.hwnd, 0, 0)
				return
			}
		}
	}
	// 文本参数先校验
	for _, td := range sp.texts {
		v := strings.TrimSpace(st.texts[td.key])
		if v == "" {
			continue
		}
		if st.id == "trim" {
			if _, ok := ffmpeg.ParseClock(v); !ok {
				st.errMsg = td.label + "格式不对，例：00:00:05 或 5"
				pInvalidateRect.Call(a.hwnd, 0, 0)
				return
			}
		}
	}
	// 选项值
	opts := map[string]string{}
	for _, o := range sp.opts {
		opts[o.key] = st.optVal(st.id, o.key)
	}
	texts := map[string]string{}
	for k, v := range st.texts {
		texts[k] = v
	}
	// 同名冲突：覆盖 / 另存 _2 / 取消
	overwrite := false
	if out, check := planOutPath(st.id, st.files, opts); check {
		if _, err := os.Stat(out); err == nil {
			r := a.askYesNoCancel("文件已存在", filepath.Base(out)+" 已经存在了。\n\n是 = 覆盖它\n否 = 自动改名另存（加 _2）\n取消 = 不开始")
			switch int32(r) {
			case idYes:
				overwrite = true
			case idNo:
				overwrite = false
			default:
				return
			}
		}
	}
	st.ensureRots()
	files := append([]string{}, st.files...)
	rots := append([]int{}, st.rots...)
	slider := st.slider
	ctx, cancel := context.WithCancel(context.Background())
	st.gen++
	gen := st.gen
	st.running = true
	st.cancel = cancel
	st.pct = 0
	st.status = "准备中…"
	go a.runToolJob(ctx, gen, st.id, files, rots, opts, texts, slider, overwrite)
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func (a *App) cancelTool() {
	st := a.ts
	if st == nil || !st.running {
		return
	}
	if st.cancel != nil {
		st.cancel()
	}
	st.status = "正在取消…"
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

func (a *App) againTool() {
	st := a.ts
	if st == nil || st.running {
		return
	}
	st.done = false
	st.errMsg = ""
	st.pct = 0
	st.status = ""
	st.outFile, st.outDir = "", ""
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

// applyToolMsg 在 UI 线程处理后台任务消息
func (a *App) applyToolMsg(m toolMsg) {
	st := a.ts
	if st == nil || m.gen != st.gen {
		return
	}
	if m.done {
		st.running = false
		st.cancel = nil
		st.done = false
		st.errMsg = ""
		st.status = ""
		if m.cancelled {
			st.status = ""
			st.pct = 0
			st.errMsg = "已取消"
		} else if m.err != "" {
			st.errMsg = m.err
			st.pct = 0
		} else {
			st.done = true
			st.outFile, st.outDir = m.outFile, m.outDir
			st.status = m.status
			st.pct = 100
		}
		pInvalidateRect.Call(a.hwnd, 0, 0)
		return
	}
	if m.status != "" {
		st.status = m.status
	}
	st.pct = m.pct
	pInvalidateRect.Call(a.hwnd, 0, 0)
}

/* ---------------- 后台执行 ---------------- */

func (a *App) runToolJob(ctx context.Context, gen int, id string, files []string, rots []int, opts map[string]string, texts map[string]string, slider int, overwrite bool) {
	post := func(m toolMsg) {
		m.gen = gen
		a.toolCh <- m
		pPostMessageW.Call(a.hwnd, wmApp, 0, 0)
	}
	done := func(err error, outFile, outDir, status string) {
		if err != nil {
			if ctx.Err() != nil {
				post(toolMsg{done: true, cancelled: true})
			} else {
				post(toolMsg{done: true, err: err.Error()})
			}
			return
		}
		post(toolMsg{done: true, pct: 100, outFile: outFile, outDir: outDir, status: status})
	}
	resolve := func(out string) string {
		if overwrite {
			return out
		}
		return uniquePath(out)
	}
	runFF := func(stage string, args []string, dur float64, from, to int32) error {
		if stage != "" {
			post(toolMsg{pct: from, status: stage})
		}
		_, err := ffmpeg.Run(ctx, args, dur, func(p int) {
			pct := from + int32(float64(to-from)*float64(p)/100)
			post(toolMsg{pct: pct})
		})
		return err
	}
	probeV := func(in string) (ffmpeg.Info, error) {
		info := ffmpeg.ProbeMedia(in)
		if !info.OK {
			return info, fmt.Errorf("%s：%s", filepath.Base(in), nz(info.Err, "读不出这个文件"))
		}
		if !info.HasVideo {
			return info, fmt.Errorf("%s 里没有视频画面", filepath.Base(in))
		}
		return info, nil
	}
	probeA := func(in string) (ffmpeg.Info, error) {
		info := ffmpeg.ProbeMedia(in)
		if !info.OK {
			return info, fmt.Errorf("%s：%s", filepath.Base(in), nz(info.Err, "读不出这个文件"))
		}
		if !info.HasAudio {
			return info, fmt.Errorf("%s 里没有音轨", filepath.Base(in))
		}
		return info, nil
	}

	switch id {
	case "trim":
		in := files[0]
		info, err := probeV(in)
		if err != nil {
			done(err, "", "", "")
			return
		}
		start, end := 0.0, info.Duration
		if s := strings.TrimSpace(texts["ta"]); s != "" {
			v, ok := ffmpeg.ParseClock(s)
			if !ok {
				done(fmt.Errorf("起点时间格式不对，例：00:00:05 或 5"), "", "", "")
				return
			}
			start = v
		}
		if s := strings.TrimSpace(texts["tb"]); s != "" {
			v, ok := ffmpeg.ParseClock(s)
			if !ok {
				done(fmt.Errorf("终点时间格式不对，例：00:01:20 或 80"), "", "", "")
				return
			}
			end = v
		}
		if start >= info.Duration {
			done(fmt.Errorf("起点 %s 超出了视频时长 %s", ffmpeg.FmtClock(start), ffmpeg.FmtClock(info.Duration)), "", "", "")
			return
		}
		if end > info.Duration {
			end = info.Duration
		}
		if end-start < 0.05 {
			done(fmt.Errorf("终点必须大于起点"), "", "", "")
			return
		}
		out := resolve(filepath.Join(filepath.Dir(in), fileBase(in)+"_cut.mp4"))
		re := opts["mode"] == "re"
		stage := "正在无损裁剪…"
		if re {
			stage = "正在精确裁剪（重编码）…"
		}
		err = runFF(stage, ffmpeg.TrimArgs(in, out, start, end, re), end-start, 2, 99)
		if err != nil {
			_ = os.Remove(out)
			done(err, "", "", "")
			return
		}
		done(nil, out, filepath.Dir(out), fmt.Sprintf("已裁剪 %s – %s · %s", ffmpeg.FmtClock(start), ffmpeg.FmtClock(end), filepath.Base(out)))

	case "compress":
		in := files[0]
		info, err := probeV(in)
		if err != nil {
			done(err, "", "", "")
			return
		}
		crf, _ := strconv.Atoi(opts["quality"])
		if crf <= 0 {
			crf = 24
		}
		res, _ := strconv.Atoi(opts["res"])
		maxH := 0
		if res > 0 && info.Height > res {
			maxH = res
		}
		out := resolve(filepath.Join(filepath.Dir(in), fileBase(in)+"_small.mp4"))
		err = runFF("正在压缩…", ffmpeg.CompressArgs(in, out, crf, maxH), info.Duration, 2, 99)
		if err != nil {
			_ = os.Remove(out)
			done(err, "", "", "")
			return
		}
		done(nil, out, filepath.Dir(out), fmt.Sprintf("已压缩 %s → %s · %s", humanSize(statSize(in)), humanSize(statSize(out)), filepath.Base(out)))

	case "vconvert":
		in := files[0]
		info, err := probeV(in)
		if err != nil {
			done(err, "", "", "")
			return
		}
		target := opts["target"]
		out := resolve(filepath.Join(filepath.Dir(in), fileBase(in)+"_conv."+target))
		err = runFF("正在转换为 "+strings.ToUpper(target)+"…", ffmpeg.ConvertVideoArgs(in, out, target), info.Duration, 2, 99)
		if err != nil {
			_ = os.Remove(out)
			done(err, "", "", "")
			return
		}
		done(nil, out, filepath.Dir(out), "已转换 · "+filepath.Base(out))

	case "vmerge":
		if len(files) < 2 {
			done(fmt.Errorf("至少需要 2 个视频"), "", "", "")
			return
		}
		post(toolMsg{pct: 1, status: "正在读取视频信息…"})
		infos := make([]ffmpeg.Info, len(files))
		totalDur := 0.0
		for i, f := range files {
			info, err := probeV(f)
			if err != nil {
				done(err, "", "", "")
				return
			}
			infos[i] = info
			totalDur += info.Duration
		}
		same := true
		for i := 1; i < len(files); i++ {
			a0, ai := infos[0], infos[i]
			if ai.Width != a0.Width || ai.Height != a0.Height || math.Abs(ai.FPS-a0.FPS) > 0.02 ||
				ai.Codec != a0.Codec || ai.HasAudio != a0.HasAudio || (a0.HasAudio && ai.ACodec != a0.ACodec) {
				same = false
				break
			}
		}
		out := resolve(filepath.Join(filepath.Dir(files[0]), fileBase(files[0])+"_merged.mp4"))
		tmp, err := os.MkdirTemp("", "ftmerge-")
		if err != nil {
			done(fmt.Errorf("创建临时目录失败：%v", err), "", "", "")
			return
		}
		defer os.RemoveAll(tmp)
		list := filepath.Join(tmp, "list.txt")
		if same {
			if err := os.WriteFile(list, []byte(ffmpeg.ConcatList(files)), 0o644); err != nil {
				done(err, "", "", "")
				return
			}
			err = runFF("参数一致，正在无损合并…", ffmpeg.ConcatCopyArgs(list, out), totalDur, 2, 99)
		} else {
			// 参数不一致：逐段统一成 H.264 + AAC 再拼接
			w, h := infos[0].Width, infos[0].Height
			if w > 1920 {
				w = 1920
			}
			if h > 1080 {
				h = 1080
			}
			w &^= 1
			h &^= 1
			if w < 16 {
				w = 1280
			}
			if h < 16 {
				h = 720
			}
			fps := int(math.Round(infos[0].FPS))
			if fps < 1 || fps > 120 {
				fps = 30
			}
			segs := make([]string, 0, len(files))
			for i, f := range files {
				if ctx.Err() != nil {
					done(ctx.Err(), "", "", "")
					return
				}
				seg := filepath.Join(tmp, fmt.Sprintf("seg_%03d.mp4", i))
				from := 2 + int32(88*float64(i)/float64(len(files)))
				to := 2 + int32(88*float64(i+1)/float64(len(files)))
				stage := fmt.Sprintf("参数不一致，统一转码 %d/%d…", i+1, len(files))
				if err := runFF(stage, ffmpeg.NormalizeSegArgs(f, seg, w, h, fps, infos[i].HasAudio, infos[i].Duration), infos[i].Duration, from, to); err != nil {
					done(err, "", "", "")
					return
				}
				segs = append(segs, seg)
			}
			if err := os.WriteFile(list, []byte(ffmpeg.ConcatList(segs)), 0o644); err != nil {
				done(err, "", "", "")
				return
			}
			err = runFF("正在拼接…", ffmpeg.ConcatCopyArgs(list, out), totalDur, 90, 99)
		}
		if err != nil {
			_ = os.Remove(out)
			done(err, "", "", "")
			return
		}
		mode := "无损合并"
		if !same {
			mode = "统一转码后合并"
		}
		done(nil, out, filepath.Dir(out), fmt.Sprintf("已合并 %d 段（%s）· %s", len(files), mode, filepath.Base(out)))

	case "aextract":
		in := files[0]
		info, err := probeA(in)
		if err != nil {
			done(err, "", "", "")
			return
		}
		mode := opts["out"]
		ext := mode
		if mode == "copy" {
			ext = ffmpeg.AudioCopyExt(info.ACodec)
		}
		out := resolve(filepath.Join(filepath.Dir(in), fileBase(in)+"_audio."+ext))
		stage := "正在提取音频…"
		if mode == "copy" {
			stage = "正在无损提取音轨…"
		}
		err = runFF(stage, ffmpeg.AudioExtractArgs(in, out, mode), info.Duration, 2, 99)
		if err != nil {
			_ = os.Remove(out)
			done(err, "", "", "")
			return
		}
		done(nil, out, filepath.Dir(out), "已提取 · "+filepath.Base(out))

	case "tomp3":
		in := files[0]
		info, err := probeA(in)
		if err != nil {
			done(err, "", "", "")
			return
		}
		kbps, _ := strconv.Atoi(opts["kbps"])
		if kbps <= 0 {
			kbps = 192
		}
		out := resolve(filepath.Join(filepath.Dir(in), fileBase(in)+"_audio.mp3"))
		err = runFF("正在转换为 MP3…", ffmpeg.ToMP3Args(in, out, kbps), info.Duration, 2, 99)
		if err != nil {
			_ = os.Remove(out)
			done(err, "", "", "")
			return
		}
		done(nil, out, filepath.Dir(out), fmt.Sprintf("已导出 · %s（%d kbps）", filepath.Base(out), kbps))

	case "amerge":
		if len(files) < 2 {
			done(fmt.Errorf("至少需要 2 个音频"), "", "", "")
			return
		}
		post(toolMsg{pct: 1, status: "正在读取音频信息…"})
		infos := make([]ffmpeg.Info, len(files))
		totalDur := 0.0
		for i, f := range files {
			info, err := probeA(f)
			if err != nil {
				done(err, "", "", "")
				return
			}
			infos[i] = info
			totalDur += info.Duration
		}
		same := true
		for i := 1; i < len(files); i++ {
			if infos[i].ACodec != infos[0].ACodec {
				same = false
				break
			}
		}
		dir0 := filepath.Dir(files[0])
		if same {
			ext := ffmpeg.AudioCopyExt(infos[0].ACodec)
			out := resolve(filepath.Join(dir0, fileBase(files[0])+"_merged."+ext))
			tmp, err := os.MkdirTemp("", "ftamerge-")
			if err != nil {
				done(fmt.Errorf("创建临时目录失败：%v", err), "", "", "")
				return
			}
			list := filepath.Join(tmp, "list.txt")
			_ = os.WriteFile(list, []byte(ffmpeg.ConcatList(files)), 0o644)
			err = runFF("编码一致，正在无损合并…", ffmpeg.ConcatCopyArgs(list, out), totalDur, 2, 99)
			_ = os.RemoveAll(tmp)
			if err == nil {
				done(nil, out, dir0, fmt.Sprintf("已合并 %d 个音频 · %s", len(files), filepath.Base(out)))
				return
			}
			if ctx.Err() != nil {
				done(ctx.Err(), "", "", "")
				return
			}
			_ = os.Remove(out)
			// 无损拼接失败就退回重编码拼接
		}
		target := opts["out"]
		out := resolve(filepath.Join(dir0, fileBase(files[0])+"_merged."+target))
		err := runFF("正在合并音频（重编码）…", ffmpeg.AudioConcatArgs(files, out, target, 192), totalDur, 2, 99)
		if err != nil {
			_ = os.Remove(out)
			done(err, "", "", "")
			return
		}
		done(nil, out, dir0, fmt.Sprintf("已合并 %d 个音频 · %s", len(files), filepath.Base(out)))

	case "aconvert":
		in := files[0]
		info, err := probeA(in)
		if err != nil {
			done(err, "", "", "")
			return
		}
		target := opts["target"]
		kbps, _ := strconv.Atoi(opts["kbps"])
		if kbps <= 0 {
			kbps = 192
		}
		out := resolve(filepath.Join(filepath.Dir(in), fileBase(in)+"_conv."+target))
		err = runFF("正在转换为 "+strings.ToUpper(target)+"…", ffmpeg.AConvertArgs(in, out, target, kbps), info.Duration, 2, 99)
		if err != nil {
			_ = os.Remove(out)
			done(err, "", "", "")
			return
		}
		done(nil, out, filepath.Dir(out), "已转换 · "+filepath.Base(out))

	case "imgmin":
		total := len(files)
		dir0 := filepath.Dir(files[0])
		var origSum, newSum int64
		target := opts["target"]
		for i, in := range files {
			if ctx.Err() != nil {
				done(ctx.Err(), "", "", "")
				return
			}
			post(toolMsg{pct: int32(100 * i / total), status: fmt.Sprintf("正在压缩 %d/%d · %s", i+1, total, filepath.Base(in))})
			ext := imgMinExt(in, target)
			if ext == "" {
				done(fmt.Errorf("%s：保持原格式只支持 JPG / PNG / WebP，请改选 JPG 或 WebP", filepath.Base(in)), "", "", "")
				return
			}
			out := uniquePath(filepath.Join(dir0, fileBase(in)+"_min"+ext))
			if err := compressOne(ctx, in, out, ext, slider); err != nil {
				_ = os.Remove(out)
				done(fmt.Errorf("%s：%v", filepath.Base(in), err), "", "", "")
				return
			}
			origSum += statSize(in)
			newSum += statSize(out)
		}
		verb, note := "已压缩", ""
		if target != "keep" {
			verb = "已转换"
		}
		if newSum >= origSum {
			note = "（体积未变小）"
		}
		done(nil, "", dir0, fmt.Sprintf("%s %d 张 · %s → %s%s", verb, total, humanSize(origSum), humanSize(newSum), note))

	case "heic":
		total := len(files)
		dir0 := filepath.Dir(files[0])
		fmtOut := opts["out"]
		ext := ".jpg"
		if fmtOut == "png" {
			ext = ".png"
		}
		for i, in := range files {
			if ctx.Err() != nil {
				done(ctx.Err(), "", "", "")
				return
			}
			post(toolMsg{pct: int32(100 * i / total), status: fmt.Sprintf("正在转换 %d/%d · %s", i+1, total, filepath.Base(in))})
			out := uniquePath(filepath.Join(dir0, fileBase(in)+"_conv"+ext))
			if _, err := ffmpeg.Run(ctx, ffmpeg.HeicArgs(in, out, fmtOut), 0, nil); err != nil {
				_ = os.Remove(out)
				done(fmt.Errorf("%s：%v", filepath.Base(in), err), "", "", "")
				return
			}
		}
		done(nil, "", dir0, fmt.Sprintf("已转换 %d 张为 %s", total, strings.ToUpper(fmtOut)))

	case "img2pdf":
		dir0 := filepath.Dir(files[0])
		out := resolve(filepath.Join(dir0, fileBase(files[0])+".pdf"))
		post(toolMsg{pct: 1, status: "正在生成 PDF…"})
		err := doc.ImagesToPDFRot(files, rots, out, opts["page"] != "orig", func(d, t int) {
			if t > 0 {
				post(toolMsg{pct: int32(2 + 96*d/t)})
			}
		})
		if err != nil {
			_ = os.Remove(out)
			done(err, "", "", "")
			return
		}
		done(nil, out, dir0, fmt.Sprintf("已生成 %d 页 · %s", len(files), filepath.Base(out)))

	case "pdf2img":
		in := files[0]
		dir0 := filepath.Dir(in)
		outDir := uniquePath(filepath.Join(dir0, fileBase(in)+"_pages"))
		dpi, _ := strconv.Atoi(opts["dpi"])
		if dpi <= 0 {
			dpi = 200
		}
		format := opts["fmt"]
		post(toolMsg{pct: 1, status: "正在准备 PDF 渲染组件…"})
		exe, err := pdfbin.Ensure(dataDir())
		if err != nil {
			done(err, "", "", "")
			return
		}
		post(toolMsg{pct: 3, status: "正在渲染 PDF 页面…"})
		got, err := doc.PDFToImages(exe, in, outDir, "ftpage", strings.TrimSpace(texts["ta"]), dpi, format, func(d, t int) {
			if t > 0 {
				post(toolMsg{pct: int32(3 + 96*d/t)})
			}
		})
		if err != nil {
			_ = os.RemoveAll(outDir)
			done(err, "", "", "")
			return
		}
		done(nil, "", outDir, fmt.Sprintf("已导出 %d 页（%d DPI %s）→ %s", len(got), dpi, strings.ToUpper(format), filepath.Base(outDir)))

	case "pdfmg":
		dir0 := filepath.Dir(files[0])
		switch opts["mode"] {
		case "merge":
			out := resolve(filepath.Join(dir0, fileBase(files[0])+"_merged.pdf"))
			post(toolMsg{pct: 1, status: "正在合并…"})
			err := doc.PDFMergeMixedRot(files, rots, out, func(d, t int) {
				if t > 0 {
					post(toolMsg{pct: int32(2 + 96*d/t)})
				}
			})
			if err != nil {
				_ = os.Remove(out)
				done(err, "", "", "")
				return
			}
			n, _ := doc.PDFPageCount(out)
			done(nil, out, dir0, fmt.Sprintf("已合并 %d 个文件 · 共 %d 页 · %s", len(files), n, filepath.Base(out)))
		case "extract":
			if len(files) != 1 {
				done(fmt.Errorf("拆出指定页只处理一个 PDF，请只保留 1 个文件"), "", "", "")
				return
			}
			in := files[0]
			outDir := uniquePath(filepath.Join(dir0, fileBase(in)+"_pages"))
			post(toolMsg{pct: 5, status: "正在拆出页面…"})
			got, err := doc.PDFExtractPages(in, outDir, strings.TrimSpace(texts["ta"]))
			if err != nil {
				_ = os.RemoveAll(outDir)
				done(err, "", "", "")
				return
			}
			done(nil, "", outDir, fmt.Sprintf("已拆出 %d 页 → %s", len(got), filepath.Base(outDir)))
		case "remove":
			if len(files) != 1 {
				done(fmt.Errorf("删除指定页只处理一个 PDF，请只保留 1 个文件"), "", "", "")
				return
			}
			in := files[0]
			out := resolve(filepath.Join(dir0, fileBase(in)+"_removed.pdf"))
			post(toolMsg{pct: 5, status: "正在删除页面…"})
			err := doc.PDFRemovePages(in, out, strings.TrimSpace(texts["ta"]))
			if err != nil {
				_ = os.Remove(out)
				done(err, "", "", "")
				return
			}
			n, _ := doc.PDFPageCount(out)
			done(nil, out, dir0, fmt.Sprintf("已删除指定页 · 剩余 %d 页 · %s", n, filepath.Base(out)))
		default:
			done(fmt.Errorf("未知操作"), "", "", "")
		}
	default:
		done(fmt.Errorf("这个工具还没实现"), "", "", "")
	}
}

/* ---------------- 图片压缩 ---------------- */

func imgMinExt(in, target string) string {
	switch target {
	case "jpg":
		return ".jpg"
	case "webp":
		return ".webp"
	}
	ext := strings.ToLower(filepath.Ext(in))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp":
		return ext
	}
	return ""
}

func compressOne(ctx context.Context, in, out, ext string, quality int) error {
	if quality < 1 {
		quality = 80
	}
	if quality > 100 {
		quality = 100
	}
	if ext == ".webp" {
		_, err := ffmpeg.Run(ctx, ffmpeg.WebPArgs(in, out, quality), 0, nil)
		return err
	}
	raw, err := os.ReadFile(in)
	if err != nil {
		return fmt.Errorf("读不了文件：%v", err)
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("图片解码失败")
	}
	var buf bytes.Buffer
	switch ext {
	case ".jpg", ".jpeg":
		if err := jpeg.Encode(&buf, flattenWhite(img), &jpeg.Options{Quality: quality}); err != nil {
			return fmt.Errorf("JPEG 编码失败：%v", err)
		}
	case ".png":
		enc := png.Encoder{CompressionLevel: png.BestCompression}
		if err := enc.Encode(&buf, img); err != nil {
			return fmt.Errorf("PNG 编码失败：%v", err)
		}
	default:
		return fmt.Errorf("不支持输出格式 %s", ext)
	}
	if err := os.WriteFile(out, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("写文件失败：%v", err)
	}
	return nil
}

// flattenWhite 有透明通道的图铺到白底上再压 JPEG
func flattenWhite(img image.Image) image.Image {
	if o, ok := img.(interface{ Opaque() bool }); ok && o.Opaque() {
		return img
	}
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Over)
	return dst
}

/* ---------------- 命令行自测（无界面跑一次工具） ---------------- */

// runCliJob 用法：FrameToolbox.exe --job <工具id> <文件...>
// 环境变量可选：FT_OPT="mode=re,quality=28"、FT_TA=起点/页范围、FT_TB=终点、FT_SLIDER=80
func runCliJob(a *App, id string, files []string) {
	sp := specOf(id)
	if sp == nil {
		logf("CLI_JOB_FAIL unknown tool %s", id)
		os.Exit(2)
	}
	opts := map[string]string{}
	for _, o := range sp.opts {
		opts[o.key] = o.vals[o.def]
	}
	for _, kv := range strings.Split(os.Getenv("FT_OPT"), ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(kv), "=")
		if !ok || k == "" {
			continue
		}
		for _, o := range sp.opts {
			if o.key != k {
				continue
			}
			set := false
			for _, vv := range o.vals {
				if vv == v {
					opts[k] = vv
					set = true
					break
				}
			}
			if !set {
				if idx, err := strconv.Atoi(v); err == nil && idx >= 0 && idx < len(o.vals) {
					opts[k] = o.vals[idx]
				}
			}
		}
	}
	texts := map[string]string{}
	for _, td := range sp.texts {
		texts[td.key] = td.def
	}
	if v := os.Getenv("FT_TA"); v != "" {
		texts["ta"] = v
	}
	if v := os.Getenv("FT_TB"); v != "" {
		texts["tb"] = v
	}
	slider := 80
	if sp.slider != nil {
		slider = sp.slider.def
		if v := os.Getenv("FT_SLIDER"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				slider = n
			}
		}
	}
	logf("CLI_JOB start tool=%s files=%v opts=%v texts=%v slider=%d", id, files, opts, texts, slider)
	ctx := context.Background()
	go a.runToolJob(ctx, 1, id, files, nil, opts, texts, slider, false)
	for m := range a.toolCh {
		if m.done {
			if m.err != "" {
				logf("CLI_JOB_FAIL tool=%s err=%s", id, m.err)
				os.Exit(2)
			}
			logf("CLI_JOB_OK tool=%s outFile=%s outDir=%s status=%s", id, m.outFile, m.outDir, m.status)
			os.Exit(0)
		}
	}
}
