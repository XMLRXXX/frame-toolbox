//go:build windows

package app

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
)

/* ---------------- 工具清单 ---------------- */

type toolDef struct {
	id, cat      string
	badge, title string
	desc, hint   string
}

var toolDefs = []toolDef{
	// 视频 5
	{"grab", "video", "帧", "视频抽帧", "逐帧预览，截取任意一帧保存为 PNG / JPG", "键盘 ← → 逐帧 · C 截取"},
	{"trim", "video", "裁", "视频裁剪", "截取视频片段，支持无损复制或精确重编码", "画面预览 · 起止双滑块"},
	{"compress", "video", "压", "视频压缩", "减小视频体积，可选画质档位和分辨率", "画面预览 · CRF 20 / 24 / 28"},
	{"vconvert", "video", "转", "视频格式转换", "MP4 / MKV / MOV / TS / WebM 互相转换", "画面预览 · H.264 / VP9"},
	{"vmerge", "video", "合", "视频合并", "多段视频按顺序拼接成一个文件", "参数一致时无损合并"},
	// 音频 4
	{"aextract", "audio", "提", "音频提取", "从视频或音频里把音轨单独拿出来", "视频源可预览 · 复制 / MP3 / FLAC"},
	{"tomp3", "audio", "MP3", "视频转 MP3", "把视频里的声音导出成 MP3", "视频源可预览 · 128 / 192 / 320"},
	{"amerge", "audio", "并", "音频合并", "多个音频首尾相接合成一个文件", "MP3 / FLAC / WAV"},
	{"aconvert", "audio", "转", "音频格式转换", "MP3 / FLAC / WAV / M4A / OGG 互转", "可选码率"},
	// 图片 2
	{"imgmin", "image", "压", "图片压缩", "批量压缩 JPG / PNG / WebP 图片", "质量 40–95 · 可转 WebP"},
	{"heic", "image", "H", "HEIC 转换", "把苹果 HEIC / HEIF 照片转成 JPG / PNG", "批量转换"},
	// 文档 3
	{"img2pdf", "doc", "PDF", "图片转 PDF", "多张图片合成一个 PDF 文档", "缩略图预览 · 逐张旋转"},
	{"pdf2img", "doc", "图", "PDF 转图片", "把 PDF 每一页导出为 PNG / JPG", "150 / 200 / 300 DPI"},
	{"pdfmg", "doc", "页", "PDF 页面管理", "合并 PDF、拆出指定页、删除指定页", "混入图片 · 可逐张旋转"},
}

type toolCat struct{ key, label string }

var toolCats = []toolCat{
	{"all", "全部"},
	{"video", "视频"},
	{"audio", "音频"},
	{"image", "图片"},
	{"doc", "文档"},
}

// releaseStage 按版本号点亮工具批次：0.1.x 视频 → 0.2.x +音频 → 0.3.x +图片 → 0.4.x +文档
var releaseStage = 4

func stageOfCat(cat string) int {
	switch cat {
	case "video":
		return 1
	case "audio":
		return 2
	case "image":
		return 3
	case "doc":
		return 4
	}
	return 9
}

// calcStage 从版本号推批次：dev / 0.4.0 以上全开
func calcStage(version string) int {
	v := strings.TrimPrefix(strings.TrimSpace(version), "v")
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return 4
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return 4
	}
	switch {
	case minor <= 1:
		return 1
	case minor == 2:
		return 2
	case minor == 3:
		return 3
	}
	return 4
}

func toolByID(id string) *toolDef {
	for i := range toolDefs {
		if toolDefs[i].id == id {
			return &toolDefs[i]
		}
	}
	return nil
}

func catLabel(key string) string {
	for _, c := range toolCats {
		if c.key == key {
			return c.label
		}
	}
	return key
}

func toolsInCat(cat string) []toolDef {
	var out []toolDef
	for _, t := range toolDefs {
		if stageOfCat(t.cat) > releaseStage {
			continue
		}
		if cat == "all" || t.cat == cat {
			out = append(out, t)
		}
	}
	return out
}

func toolCountInCat(cat string) int {
	n := 0
	for _, t := range toolDefs {
		if stageOfCat(t.cat) > releaseStage {
			continue
		}
		if cat == "all" || t.cat == cat {
			n++
		}
	}
	return n
}

/* ---------------- 参数定义 ---------------- */

type optDef struct {
	key, label string
	choices    []string
	vals       []string
	def        int
}

type textDef struct {
	key, label, ph, def string
	numeric             bool // 只收数字/冒号/点/逗号/横杠/空格
}

type sliderDef struct {
	key, label    string
	min, max, def int
}

type toolSpec struct {
	accept string // video / audio / av / image / heic / pdf / pdfmix
	multi  bool
	opts   []optDef
	texts  []textDef
	slider *sliderDef
}

func opt(key, label string, def int, vals []string, choices []string) optDef {
	return optDef{key: key, label: label, choices: choices, vals: vals, def: def}
}

func specOf(id string) *toolSpec {
	switch id {
	case "trim":
		return &toolSpec{
			accept: "video",
			texts: []textDef{
				{key: "ta", label: "起点", ph: "留空 = 开头，例：00:00:05 或 5", numeric: true},
				{key: "tb", label: "终点", ph: "留空 = 结尾，例：00:01:20 或 80", numeric: true},
			},
			opts: []optDef{
				opt("mode", "裁剪方式", 0, []string{"copy", "re"}, []string{"无损复制（快）", "精确重编码"}),
			},
		}
	case "compress":
		return &toolSpec{
			accept: "video",
			opts: []optDef{
				opt("quality", "质量档位", 1, []string{"20", "24", "28"}, []string{"高（体积大）", "中（推荐）", "小（压得狠）"}),
				opt("res", "分辨率", 0, []string{"0", "1080", "720", "480"}, []string{"原画", "1080p", "720p", "480p"}),
			},
		}
	case "vconvert":
		return &toolSpec{
			accept: "video",
			opts: []optDef{
				opt("target", "输出格式", 0, []string{"mp4", "mkv", "mov", "ts", "webm"}, []string{"MP4", "MKV", "MOV", "TS", "WebM"}),
			},
		}
	case "vmerge":
		return &toolSpec{accept: "video", multi: true}
	case "aextract":
		return &toolSpec{
			accept: "av",
			opts: []optDef{
				opt("out", "输出", 0, []string{"copy", "mp3", "flac", "wav"}, []string{"原样复制", "MP3", "FLAC", "WAV"}),
			},
		}
	case "tomp3":
		return &toolSpec{
			accept: "av",
			opts: []optDef{
				opt("kbps", "码率", 1, []string{"128", "192", "320"}, []string{"128 kbps", "192 kbps", "320 kbps"}),
			},
		}
	case "amerge":
		return &toolSpec{
			accept: "audio",
			multi:  true,
			opts: []optDef{
				opt("out", "输出格式", 0, []string{"mp3", "flac", "wav"}, []string{"MP3", "FLAC", "WAV"}),
			},
		}
	case "aconvert":
		return &toolSpec{
			accept: "audio",
			opts: []optDef{
				opt("target", "输出格式", 0, []string{"mp3", "flac", "wav", "m4a", "ogg"}, []string{"MP3", "FLAC", "WAV", "M4A", "OGG"}),
				opt("kbps", "码率（有损格式）", 1, []string{"128", "192", "320"}, []string{"128 kbps", "192 kbps", "320 kbps"}),
			},
		}
	case "imgmin":
		return &toolSpec{
			accept: "image",
			multi:  true,
			opts: []optDef{
				opt("target", "输出格式", 0, []string{"keep", "jpg", "webp"}, []string{"保持原格式", "JPG", "WebP"}),
			},
			slider: &sliderDef{key: "quality", label: "质量", min: 40, max: 95, def: 80},
		}
	case "heic":
		return &toolSpec{
			accept: "heic",
			multi:  true,
			opts: []optDef{
				opt("out", "输出格式", 0, []string{"jpg", "png"}, []string{"JPG", "PNG"}),
			},
		}
	case "img2pdf":
		return &toolSpec{
			accept: "image",
			multi:  true,
			opts: []optDef{
				opt("page", "页面", 0, []string{"a4", "orig"}, []string{"A4 居中留白", "原始尺寸"}),
			},
		}
	case "pdf2img":
		return &toolSpec{
			accept: "pdf",
			texts: []textDef{
				{key: "ta", label: "页范围", ph: "留空 = 全部，例：1-3,5", numeric: true},
			},
			opts: []optDef{
				opt("dpi", "清晰度", 1, []string{"150", "200", "300"}, []string{"150 DPI", "200 DPI", "300 DPI"}),
				opt("fmt", "输出格式", 0, []string{"png", "jpg"}, []string{"PNG", "JPG"}),
			},
		}
	case "pdfmg":
		return &toolSpec{
			accept: "pdfmix",
			multi:  true,
			opts: []optDef{
				opt("mode", "操作", 0, []string{"merge", "extract", "remove"}, []string{"合并全部", "拆出指定页", "删除指定页"}),
			},
			texts: []textDef{
				{key: "ta", label: "页码（拆出 / 删除时生效）", ph: "例：1-3,5", numeric: true},
			},
		}
	}
	return nil
}

/* ---------------- 可接受的文件类型 ---------------- */

var (
	extVideo = []string{".mp4", ".mov", ".mkv", ".avi", ".webm", ".flv", ".wmv", ".m4v", ".ts", ".mts", ".mpg", ".mpeg", ".3gp"}
	extAudio = []string{".mp3", ".wav", ".flac", ".aac", ".m4a", ".ogg", ".wma", ".opus", ".wv", ".aiff", ".aif"}
	extImage = []string{".jpg", ".jpeg", ".png", ".webp", ".bmp", ".gif", ".tif", ".tiff"}
	extHeic  = []string{".heic", ".heif"}
)

type acceptDesc struct {
	title, label string
	exts         []string
}

func acceptInfo(accept string) acceptDesc {
	switch accept {
	case "video":
		return acceptDesc{"选择视频", "MP4 / MOV / MKV / AVI / WebM / FLV / TS 等", extVideo}
	case "audio":
		return acceptDesc{"选择音频", "MP3 / WAV / FLAC / AAC / M4A / OGG 等", extAudio}
	case "av":
		return acceptDesc{"选择视频或音频", "视频或音频文件都可以", append(append([]string{}, extVideo...), extAudio...)}
	case "image":
		return acceptDesc{"选择图片", "JPG / PNG / WebP / BMP / GIF / TIFF", extImage}
	case "heic":
		return acceptDesc{"选择 HEIC 照片", "HEIC / HEIF", extHeic}
	case "pdf":
		return acceptDesc{"选择 PDF", "PDF 文档", []string{".pdf"}}
	case "pdfmix":
		return acceptDesc{"选择 PDF 或图片", "PDF / JPG / PNG / WebP", append([]string{".pdf"}, extImage...)}
	}
	return acceptDesc{"选择文件", "", nil}
}

func (d acceptDesc) filterString() string {
	var pats []string
	for _, e := range d.exts {
		pats = append(pats, "*"+e)
	}
	// OpenFileName 的 filter 本身以 \0 分隔
	return d.title + " (" + strings.Join(pats, ";") + ")\x00" + strings.Join(pats, ";") + "\x00所有文件\x00*.*\x00\x00"
}

func acceptMatch(accept, path string) bool {
	d := acceptInfo(accept)
	ext := strings.ToLower(filepath.Ext(path))
	for _, e := range d.exts {
		if e == ext {
			return true
		}
	}
	return false
}

/* ---------------- 工具页状态 ---------------- */

type toolState struct {
	id      string
	files   []string
	opt     map[string]int
	texts   map[string]string
	slider  int
	fs      int32                  // 多文件列表滚动偏移
	meta    string                 // 单文件信息行（选择文件时探测一次）
	preview *toolPreview           // 单文件视频预览（0.7.0 起）
	rots    []int                  // 与 files 对齐的图片旋转角度（顺时针 0/90/180/270）
	thumbs  map[string]*thumbEntry // 图片缩略图缓存（PDF 图片列表用）

	// 运行状态
	running bool
	cancel  context.CancelFunc
	gen     int
	pct     int32
	status  string
	done    bool
	outFile string
	outDir  string
	errMsg  string
}

func newToolState(id string) *toolState {
	st := &toolState{id: id, opt: map[string]int{}, texts: map[string]string{}}
	if sp := specOf(id); sp != nil {
		for _, o := range sp.opts {
			st.opt[o.key] = o.def
		}
		for _, t := range sp.texts {
			st.texts[t.key] = t.def
		}
		if sp.slider != nil {
			st.slider = sp.slider.def
		}
	}
	return st
}

// optVal 取选项当前对应的值字符串
func (st *toolState) optVal(id, key string) string {
	sp := specOf(id)
	if sp == nil {
		return ""
	}
	for _, o := range sp.opts {
		if o.key == key {
			i := st.opt[key]
			if i < 0 || i >= len(o.vals) {
				return o.vals[o.def]
			}
			return o.vals[i]
		}
	}
	return ""
}

/* ---------------- 提示信息 ---------------- */

type toolMsg struct {
	gen       int
	pct       int32
	status    string
	done      bool
	cancelled bool
	outFile   string
	outDir    string
	err       string
}
