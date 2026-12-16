package doc

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"

	_ "image/gif"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const (
	a4W      = 595.28
	a4H      = 841.89
	a4Margin = 24.0
)

type pdfPage struct {
	jpg    []byte
	pw, ph int     // 像素
	cs     string  // DeviceRGB / DeviceGray
	dw, dh float64 // 在页面上的显示尺寸(pt)
	ox, oy float64 // 左下角坐标(pt)
	pwPt   float64 // 页面宽(pt)
	phPt   float64 // 页面高(pt)
}

// ImagesToPDF 把多张图片合成一个 PDF 文件。
// a4=true：每页 A4 竖版，图片等比缩放居中、四周留白；false：页面按原图尺寸（96dpi 换算 pt）。
func ImagesToPDF(files []string, out string, a4 bool, onStep func(done, total int)) error {
	return ImagesToPDFRot(files, nil, out, a4, onStep)
}

// ImagesToPDFRot 同 ImagesToPDF，可按顺序为每张图指定顺时针旋转角度（0/90/180/270）。
func ImagesToPDFRot(files []string, rots []int, out string, a4 bool, onStep func(done, total int)) error {
	if len(files) == 0 {
		return fmt.Errorf("没有图片")
	}
	var pages []pdfPage
	for i, f := range files {
		rot := 0
		if i < len(rots) {
			rot = rots[i]
		}
		pg, err := loadImagePage(f, a4, rot)
		if err != nil {
			return fmt.Errorf("%s：%v", filepath.Base(f), err)
		}
		pages = append(pages, pg)
		if onStep != nil {
			onStep(i+1, len(files))
		}
	}

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	n := len(pages)
	maxID := 2 + 3*n
	offsets := make([]int64, maxID+1)

	writeObj := func(id int, head string, stream []byte) {
		offsets[id] = int64(buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n", id)
		if stream != nil {
			buf.WriteString(head)
			buf.WriteString("\nstream\n")
			buf.Write(stream)
			buf.WriteString("\nendstream\nendobj\n")
		} else {
			buf.WriteString(head)
			buf.WriteString("\nendobj\n")
		}
	}

	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>", nil)
	var kids strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&kids, "%d 0 R ", 3+3*i)
	}
	writeObj(2, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.TrimSpace(kids.String()), n), nil)

	for i, pg := range pages {
		pageID, contID, imgID := 3+3*i, 4+3*i, 5+3*i
		pageDict := fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /XObject << /Im0 %d 0 R >> /ProcSet [/PDF /ImageC] >> /Contents %d 0 R >>",
			pg.pwPt, pg.phPt, imgID, contID)
		writeObj(pageID, pageDict, nil)
		content := fmt.Sprintf("q %.2f 0 0 %.2f %.2f %.2f cm /Im0 Do Q", pg.dw, pg.dh, pg.ox, pg.oy)
		writeObj(contID, fmt.Sprintf("<< /Length %d >>", len(content)), []byte(content))
		imgDict := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /%s /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>",
			pg.pw, pg.ph, pg.cs, len(pg.jpg))
		writeObj(imgID, imgDict, pg.jpg)
	}

	xref := int64(buf.Len())
	fmt.Fprintf(&buf, "xref\n0 %d\n", maxID+1)
	buf.WriteString("0000000000 65535 f \n")
	for id := 1; id <= maxID; id++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[id])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", maxID+1, xref)

	if dir := filepath.Dir(out); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
	}
	if err := os.WriteFile(out, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("写 PDF 失败：%v", err)
	}
	return nil
}

// loadImagePage 读一张图，转成可嵌入 PDF 的 JPEG 字节并算好版面
func loadImagePage(path string, a4 bool, rot int) (pdfPage, error) {
	pg := pdfPage{cs: "DeviceRGB"}
	raw, err := os.ReadFile(path)
	if err != nil {
		return pg, fmt.Errorf("读不了文件：%v", err)
	}
	rot = normalizeRotation(rot)
	// JPEG 且是常规 RGB/灰度、未旋转：原样嵌入，不二次压缩
	ext := strings.ToLower(filepath.Ext(path))
	if rot == 0 && (ext == ".jpg" || ext == ".jpeg") {
		if cfg, err := jpeg.DecodeConfig(bytes.NewReader(raw)); err == nil {
			switch cfg.ColorModel {
			case color.YCbCrModel:
				pg.jpg, pg.pw, pg.ph, pg.cs = raw, cfg.Width, cfg.Height, "DeviceRGB"
			case color.GrayModel:
				pg.jpg, pg.pw, pg.ph, pg.cs = raw, cfg.Width, cfg.Height, "DeviceGray"
			}
		}
	}
	if pg.jpg == nil {
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			return pg, fmt.Errorf("图片解码失败（%v）", err)
		}
		dst := flattenRotate(img, rot)
		var jb bytes.Buffer
		if err := jpeg.Encode(&jb, dst, &jpeg.Options{Quality: 92}); err != nil {
			return pg, fmt.Errorf("JPEG 编码失败（%v）", err)
		}
		pg.jpg, pg.pw, pg.ph, pg.cs = jb.Bytes(), dst.Bounds().Dx(), dst.Bounds().Dy(), "DeviceRGB"
	}
	if pg.pw <= 0 || pg.ph <= 0 {
		return pg, fmt.Errorf("图片尺寸无效")
	}
	if a4 {
		pg.pwPt, pg.phPt = a4W, a4H
		areaW, areaH := a4W-2*a4Margin, a4H-2*a4Margin
		sc := areaW / float64(pg.pw)
		if float64(pg.ph)*sc > areaH {
			sc = areaH / float64(pg.ph)
		}
		pg.dw, pg.dh = float64(pg.pw)*sc, float64(pg.ph)*sc
		pg.ox = (a4W - pg.dw) / 2
		pg.oy = (a4H - pg.dh) / 2
	} else {
		// 96dpi 像素 → pt
		pg.dw, pg.dh = float64(pg.pw)*72.0/96.0, float64(pg.ph)*72.0/96.0
		pg.pwPt, pg.phPt = pg.dw, pg.dh
		pg.ox, pg.oy = 0, 0
	}
	return pg, nil
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if dir := filepath.Dir(dst); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
	}
	return os.WriteFile(dst, b, 0o644)
}
