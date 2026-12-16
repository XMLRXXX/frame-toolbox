//go:build windows

package app

import (
	"bytes"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/bmp"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const (
	thumbSize    = 64
	richRowH     = int32(78)
	richRowStep  = int32(84)
	thumbBoxSize = int32(58)
)

// thumbEntry 一张图片的 64x64 缩略图，按 0/90/180/270 缓存四份 DIB。
type thumbEntry struct {
	img    *image.RGBA
	bms    [4]*bitmap
	failed bool
}

func (e *thumbEntry) drop() {
	if e == nil {
		return
	}
	for i := range e.bms {
		if e.bms[i] != nil {
			e.bms[i].free()
			e.bms[i] = nil
		}
	}
}

func normalizeDeg(rot int) int {
	rot %= 360
	if rot < 0 {
		rot += 360
	}
	return rot
}

// isImageInputFile 判断这个文件是不是可作为图片页处理的图片。
func isImageInputFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	for _, e := range extImage {
		if ext == e {
			return true
		}
	}
	return false
}

// pdfImageListMode 图片转 PDF、PDF 页面管理这两个工具用带缩略图的文件列表。
func pdfImageListMode(id string) bool {
	return id == "img2pdf" || id == "pdfmg"
}

func toolListRowMetrics(id string) (rowH, step int32) {
	if pdfImageListMode(id) {
		return richRowH, richRowStep
	}
	return 48, 54
}

// ensureRots 保证 rots 和 files 一样长，缺失的补 0°。
func (st *toolState) ensureRots() {
	for len(st.rots) < len(st.files) {
		st.rots = append(st.rots, 0)
	}
	if len(st.rots) > len(st.files) {
		st.rots = st.rots[:len(st.files)]
	}
}

func (st *toolState) rotAt(i int) int {
	if st != nil && i >= 0 && i < len(st.rots) {
		return normalizeDeg(st.rots[i])
	}
	return 0
}

func rotLabel(rot int) string {
	switch normalizeDeg(rot) {
	case 90:
		return "右转 90°"
	case 180:
		return "旋转 180°"
	case 270:
		return "左转 90°"
	}
	return "原方向"
}

// makeThumbRGBA 把图片等比缩到 64x64 方图里（四周留一点边）。
func makeThumbRGBA(src image.Image) *image.RGBA {
	bg := color.RGBA{R: 0x0c, G: 0x12, B: 0x19, A: 255}
	dst := image.NewRGBA(image.Rect(0, 0, thumbSize, thumbSize))
	xdraw.Draw(dst, dst.Bounds(), image.NewUniform(bg), image.Point{}, xdraw.Src)
	if src == nil {
		return dst
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return dst
	}
	box := 56.0
	fw, fh := box, box
	if w > h {
		fh = box * float64(h) / float64(w)
	} else {
		fw = box * float64(w) / float64(h)
	}
	dw := int(math.Round(fw))
	dh := int(math.Round(fh))
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	ox := (thumbSize - dw) / 2
	oy := (thumbSize - dh) / 2
	xdraw.ApproxBiLinear.Scale(dst, image.Rect(ox, oy, ox+dw, oy+dh), src, b, xdraw.Over, nil)
	return dst
}

// rotateThumbCW 顺时针旋转 64x64 缩略图。
func rotateThumbCW(src *image.RGBA, rot int) *image.RGBA {
	rot = normalizeDeg(rot)
	if rot == 0 || src == nil {
		return src
	}
	n := src.Bounds().Dx()
	dst := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var sx, sy int
			switch rot {
			case 90:
				sx, sy = y, n-1-x
			case 180:
				sx, sy = n-1-x, n-1-y
			case 270:
				sx, sy = n-1-y, x
			}
			dst.SetRGBA(x, y, src.RGBAAt(sx, sy))
		}
	}
	return dst
}

func (e *thumbEntry) bitmapAt(rot int) *bitmap {
	if e == nil || e.failed || e.img == nil {
		return nil
	}
	idx := normalizeDeg(rot) / 90
	if e.bms[idx] == nil {
		img := e.img
		if idx != 0 {
			img = rotateThumbCW(e.img, idx*90)
		}
		e.bms[idx] = imageToBitmap(img)
	}
	return e.bms[idx]
}

// thumbAt 取某张图的缩略图（按路径缓存，首次访问时解码）。
func (st *toolState) thumbAt(path string, rot int) *bitmap {
	if st == nil {
		return nil
	}
	if st.thumbs == nil {
		st.thumbs = map[string]*thumbEntry{}
	}
	key := strings.ToLower(path)
	e := st.thumbs[key]
	if e == nil {
		e = &thumbEntry{}
		raw, err := os.ReadFile(path)
		if err == nil {
			if img, _, decErr := image.Decode(bytes.NewReader(raw)); decErr == nil {
				e.img = makeThumbRGBA(img)
			}
		}
		if e.img == nil {
			e.failed = true
		}
		st.thumbs[key] = e
	}
	return e.bitmapAt(rot)
}

func (st *toolState) dropThumbs() {
	if st == nil {
		return
	}
	for _, e := range st.thumbs {
		e.drop()
	}
	st.thumbs = nil
}

// retainThumbs 只保留当前列表里还存在的缩略图，删掉文件或换列表时释放多余的。
func (st *toolState) retainThumbs() {
	if st == nil || len(st.thumbs) == 0 {
		return
	}
	keep := map[string]bool{}
	for _, f := range st.files {
		keep[strings.ToLower(f)] = true
	}
	for k, e := range st.thumbs {
		if !keep[k] {
			e.drop()
			delete(st.thumbs, k)
		}
	}
}
