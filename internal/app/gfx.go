//go:build windows

package app

import (
	"image"
	"image/color"
	"syscall"
	"unsafe"
)

// gfx 封装一次绘制用的 HDC 和缩放比。
type gfx struct {
	hdc   uintptr
	scale float64
	oy    int32
	fonts map[fontKey]uintptr
}

type fontKey struct {
	size   int32
	weight int32
}

func newGfx(hdc uintptr, scale float64) *gfx {
	return &gfx{hdc: hdc, scale: scale, fonts: map[fontKey]uintptr{}}
}

func (g *gfx) px(v int32) int32 { return int32(float64(v)*g.scale + 0.5) }

func (g *gfx) rc(x, y, w, h int32) rect {
	return rect{g.px(x), g.px(y + g.oy), g.px(x + w), g.px(y + h + g.oy)}
}

// ---- 画刷与画笔 ----

func fillRectColor(hdc uintptr, r rect, c uint32) {
	br, _, _ := pCreateSolidBrush.Call(uintptr(c))
	if br == 0 {
		return
	}
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), br)
	pDeleteObject.Call(br)
}

func (g *gfx) fill(x, y, w, h int32, c uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	fillRectColor(g.hdc, g.rc(x, y, w, h), c)
}

func (g *gfx) rectLine(x, y, w, h int32, c uint32, thick int32) {
	if w <= 0 || h <= 0 {
		return
	}
	pen, _, _ := pCreatePen.Call(psSolid, uintptr(g.px(thick)), uintptr(c))
	old, _, _ := pSelectObject.Call(g.hdc, pen)
	br, _, _ := pCreateSolidBrush.Call(nullPen)
	ob, _, _ := pSelectObject.Call(g.hdc, br)
	r := g.rc(x, y, w, h)
	// Rectangle 会盖住右/下边，减 1 像素对齐
	r.Right--
	r.Bottom--
	pRectangle.Call(g.hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom))
	pSelectObject.Call(g.hdc, ob)
	pDeleteObject.Call(br)
	pSelectObject.Call(g.hdc, old)
	pDeleteObject.Call(pen)
}

func (g *gfx) roundRect(x, y, w, h, rad int32, fillColor, borderColor uint32, borderThick int32) {
	if w <= 0 || h <= 0 {
		return
	}
	r := g.rc(x, y, w, h)
	if borderColor != 0 {
		pen, _, _ := pCreatePen.Call(psSolid, uintptr(g.px(borderThick)), uintptr(borderColor))
		old, _, _ := pSelectObject.Call(g.hdc, pen)
		br, _, _ := pCreateSolidBrush.Call(uintptr(fillColor))
		ob, _, _ := pSelectObject.Call(g.hdc, br)
		pRoundRect.Call(g.hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom),
			uintptr(g.px(rad*2)), uintptr(g.px(rad*2)))
		pSelectObject.Call(g.hdc, ob)
		pDeleteObject.Call(br)
		pSelectObject.Call(g.hdc, old)
		pDeleteObject.Call(pen)
		return
	}
	br, _, _ := pCreateSolidBrush.Call(uintptr(fillColor))
	old, _, _ := pSelectObject.Call(g.hdc, br)
	pen, _, _ := pCreatePen.Call(psSolid, 1, uintptr(fillColor))
	op, _, _ := pSelectObject.Call(g.hdc, pen)
	pRoundRect.Call(g.hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom),
		uintptr(g.px(rad*2)), uintptr(g.px(rad*2)))
	pSelectObject.Call(g.hdc, op)
	pDeleteObject.Call(pen)
	pSelectObject.Call(g.hdc, old)
	pDeleteObject.Call(br)
}

func (g *gfx) circle(cx, cy, r int32, fillColor uint32) {
	br, _, _ := pCreateSolidBrush.Call(uintptr(fillColor))
	old, _, _ := pSelectObject.Call(g.hdc, br)
	pen, _, _ := pCreatePen.Call(psSolid, 1, uintptr(fillColor))
	op, _, _ := pSelectObject.Call(g.hdc, pen)
	pEllipse.Call(g.hdc, uintptr(g.px(cx-r)), uintptr(g.px(cy-r+g.oy)), uintptr(g.px(cx+r)), uintptr(g.px(cy+r+g.oy)))
	pSelectObject.Call(g.hdc, op)
	pDeleteObject.Call(pen)
	pSelectObject.Call(g.hdc, old)
	pDeleteObject.Call(br)
}

func (g *gfx) hline(x, y, w int32, c uint32) {
	pen, _, _ := pCreatePen.Call(psSolid, uintptr(max32(1, g.px(1))), uintptr(c))
	old, _, _ := pSelectObject.Call(g.hdc, pen)
	pMoveToEx.Call(g.hdc, uintptr(g.px(x)), uintptr(g.px(y+g.oy)), 0)
	pLineTo.Call(g.hdc, uintptr(g.px(x+w)), uintptr(g.px(y+g.oy)))
	pSelectObject.Call(g.hdc, old)
	pDeleteObject.Call(pen)
}

func (g *gfx) vline(x, y, h int32, c uint32) {
	pen, _, _ := pCreatePen.Call(psSolid, uintptr(max32(1, g.px(1))), uintptr(c))
	old, _, _ := pSelectObject.Call(g.hdc, pen)
	pMoveToEx.Call(g.hdc, uintptr(g.px(x)), uintptr(g.px(y+g.oy)), 0)
	pLineTo.Call(g.hdc, uintptr(g.px(x)), uintptr(g.px(y+h+g.oy)))
	pSelectObject.Call(g.hdc, old)
	pDeleteObject.Call(pen)
}

func max32(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
}

func min32(a, b int32) int32 {
	if a < b {
		return a
	}
	return b
}

// ---- 文字 ----

func (g *gfx) font(size, weight int32) uintptr {
	k := fontKey{size, weight}
	if h, ok := g.fonts[k]; ok {
		return h
	}
	face := utf16p("Microsoft YaHei UI")
	h, _, _ := pCreateFontW.Call(
		uintptr(-g.px(size)), // 高
		0,                    // 宽
		0, 0,                 // 角度
		uintptr(weight),
		0, 0, 0, // 斜体/下划线/删除线
		1, 0, 0, 5, // charset=1 默认，quality=5 清晰
		0,
		uintptr(unsafe.Pointer(face)),
	)
	if h == 0 {
		face2 := utf16p("Microsoft YaHei")
		h, _, _ = pCreateFontW.Call(uintptr(-g.px(size)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0,
			uintptr(unsafe.Pointer(face2)))
	}
	g.fonts[k] = h
	return h
}

func (g *gfx) textW(s string, size, weight int32) int32 {
	if s == "" {
		return 0
	}
	h := g.font(size, weight)
	pSelectObject.Call(g.hdc, h)
	u := syscall.StringToUTF16(s)
	var sz sizeS
	pGetTextExtent.Call(g.hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&sz)))
	return int32(float64(sz.CX) / g.scale)
}

// text 在给定矩形内画一行文字。align: 0 左 1 中 2 右
func (g *gfx) text(s string, x, y, w, h int32, size, weight int32, c uint32, align int32) {
	if s == "" || w <= 0 || h <= 0 {
		return
	}
	hf := g.font(size, weight)
	old, _, _ := pSelectObject.Call(g.hdc, hf)
	pSetBkMode.Call(g.hdc, 1) // TRANSPARENT
	pSetTextColor.Call(g.hdc, uintptr(c))
	u, _ := syscall.UTF16FromString(s)
	r := g.rc(x, y, w, h)
	f := uint32(dtSingleLine | dtVCenter | dtNoPrefix | dtEndEllipsis)
	switch align {
	case 1:
		f |= dtCenter
	case 2:
		f |= dtRight
	default:
		f |= dtLeft
	}
	pDrawTextW.Call(g.hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1),
		uintptr(unsafe.Pointer(&r)), uintptr(f))
	pSelectObject.Call(g.hdc, old)
}

// textWrap 多行（自动换行）
func (g *gfx) textWrap(s string, x, y, w, h int32, size, weight int32, c uint32) {
	if s == "" || w <= 0 || h <= 0 {
		return
	}
	hf := g.font(size, weight)
	old, _, _ := pSelectObject.Call(g.hdc, hf)
	pSetBkMode.Call(g.hdc, 1)
	pSetTextColor.Call(g.hdc, uintptr(c))
	u, _ := syscall.UTF16FromString(s)
	r := g.rc(x, y, w, h)
	pDrawTextW.Call(g.hdc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1),
		uintptr(unsafe.Pointer(&r)), uintptr(dtLeft|dtWordBreak|dtNoPrefix))
	pSelectObject.Call(g.hdc, old)
}

// ---- 位图 ----

type bitmap struct {
	dc    uintptr
	bmp   uintptr
	old   uintptr
	W, H  int32
	bits  uintptr
	pix32 *[]uint32
}

// newBitmap 用 32bpp DIB 建一张位图，便于直接写像素
func newBitmap(w, h int32) *bitmap {
	if w <= 0 || h <= 0 {
		w, h = 1, 1
	}
	screen, _, _ := pGetDC.Call(0)
	dc, _, _ := pCreateCompatDC.Call(screen)
	pReleaseDC.Call(0, screen)
	if dc == 0 {
		return nil
	}
	bi := bitmapInfo{}
	bi.Header.Size = uint32(unsafe.Sizeof(bi.Header))
	bi.Header.Width = w
	bi.Header.Height = -h // 负数 = 自上而下
	bi.Header.Planes = 1
	bi.Header.BitCount = 32
	bi.Header.Compression = 0
	var bits unsafe.Pointer
	bmp, _, _ := pCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		pDeleteDC.Call(dc)
		return nil
	}
	old, _, _ := pSelectObject.Call(dc, bmp)
	bm := &bitmap{dc: dc, bmp: bmp, old: old, W: w, H: h, bits: uintptr(bits)}
	return bm
}

func (b *bitmap) free() {
	if b == nil {
		return
	}
	if b.dc != 0 {
		pSelectObject.Call(b.dc, b.old)
		pDeleteDC.Call(b.dc)
	}
	if b.bmp != 0 {
		pDeleteObject.Call(b.bmp)
	}
	b.dc, b.bmp = 0, 0
}

// imageToBitmap 把 image.Image 画进一张新 DIB
func imageToBitmap(img image.Image) *bitmap {
	if img == nil {
		return nil
	}
	b := img.Bounds()
	w, h := int32(b.Dx()), int32(b.Dy())
	bm := newBitmap(w, h)
	if bm == nil {
		return nil
	}
	buf := make([]uint32, w*h)
	i := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a < 0x8000 {
				// 透明处填成界面底色，避免出现黑块
				buf[i] = (colBg&0xFF)<<16 | (colBg&0xFF00) | (colBg >> 16)
			} else {
				// DIB 内存第一字节是 Blue，这里按小端拼成 R<<16|G<<8|B。
				// 顺序写反的话红蓝会互换：暖色画面看着发蓝发青，青色天空变橙。
				buf[i] = uint32(r>>8)<<16 | uint32(g>>8)<<8 | uint32(bl>>8)
			}
			i++
		}
	}
	copyToBits(bm, buf)
	return bm
}

func copyToBits(bm *bitmap, buf []uint32) {
	if bm == nil || bm.bits == 0 {
		return
	}
	n := int(bm.W) * int(bm.H)
	if n > len(buf) {
		n = len(buf)
	}
	dst := unsafe.Slice((*uint32)(unsafe.Pointer(bm.bits)), int(bm.W)*int(bm.H))
	copy(dst[:n], buf[:n])
}

func (b *bitmap) fillColor(c color.RGBA) {
	n := int(b.W) * int(b.H)
	buf := make([]uint32, n)
	v := uint32(c.B)<<16 | uint32(c.G)<<8 | uint32(c.R)
	for i := range buf {
		buf[i] = v
	}
	for i := 0; i < n; i++ {
		buf[i] = v
	}
	copyToBits(b, buf)
}

// bitmapToImage 把 DIB 转成 RGBA，便于存 PNG
func bitmapToImage(b *bitmap) *image.RGBA {
	if b == nil || b.bits == 0 {
		return nil
	}
	dst := image.NewRGBA(image.Rect(0, 0, int(b.W), int(b.H)))
	src := unsafe.Slice((*uint32)(unsafe.Pointer(b.bits)), int(b.W)*int(b.H))
	for i, v := range src {
		dst.Pix[i*4+0] = byte(v >> 16)
		dst.Pix[i*4+1] = byte(v >> 8)
		dst.Pix[i*4+2] = byte(v)
		dst.Pix[i*4+3] = 255
	}
	return dst
}

// blit 把位图贴到目标 DC 的指定位置，dw/dh 为 0 表示原始大小
func (b *bitmap) blit(dst uintptr, dx, dy, dw, dh int32) {
	if b == nil || b.dc == 0 {
		return
	}
	if dw <= 0 || dh <= 0 {
		dw, dh = b.W, b.H
	}
	pSetStretchMode.Call(dst, halftone)
	pStretchBlt.Call(dst, uintptr(dx), uintptr(dy), uintptr(dw), uintptr(dh),
		b.dc, 0, 0, uintptr(b.W), uintptr(b.H), srccopy|captureBlt)
}

// blit1to1 原尺寸贴图，不拉伸；缩略图缓存在滚动时走这条，比 StretchBlt 快一个量级
func (b *bitmap) blit1to1(dst uintptr, dx, dy int32) {
	if b == nil || b.dc == 0 {
		return
	}
	pBitBlt.Call(dst, uintptr(dx), uintptr(dy), uintptr(b.W), uintptr(b.H), b.dc, 0, 0, srccopy)
}

// blitPart 只贴位图的一块（用于缩略图带取格子）
func (b *bitmap) blitPart(dst uintptr, sx, sy, sw, sh, dx, dy, dw, dh int32) {
	if b == nil || b.dc == 0 {
		return
	}
	pSetStretchMode.Call(dst, halftone)
	pStretchBlt.Call(dst, uintptr(dx), uintptr(dy), uintptr(dw), uintptr(dh),
		b.dc, uintptr(sx), uintptr(sy), uintptr(sw), uintptr(sh), srccopy|captureBlt)
}
