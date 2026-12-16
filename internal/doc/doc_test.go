package doc

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func makePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 3), uint8(y * 5), 180, 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestParsePagesSpec(t *testing.T) {
	p, all, err := ParsePagesSpec("", 10)
	if err != nil || !all || len(p) != 0 {
		t.Fatalf("empty: %v %v %v", p, all, err)
	}
	p, all, err = ParsePagesSpec("3，1-2,2、5", 10)
	if err != nil || all || len(p) != 4 || p[0] != 1 || p[3] != 5 {
		t.Fatalf("spec: %v %v %v", p, all, err)
	}
	if _, _, err := ParsePagesSpec("1-20", 10); err == nil {
		t.Fatal("want range error")
	}
	if _, _, err := ParsePagesSpec("0", 10); err == nil {
		t.Fatal("want zero error")
	}
	if _, _, err := ParsePagesSpec("abc", 10); err == nil {
		t.Fatal("want format error")
	}
}

func TestPDFPipeline(t *testing.T) {
	dir := t.TempDir()
	img1 := filepath.Join(dir, "a.png")
	img2 := filepath.Join(dir, "b.png")
	makePNG(t, img1, 400, 300)
	makePNG(t, img2, 300, 400)

	p1 := filepath.Join(dir, "one.pdf")
	if err := ImagesToPDF([]string{img1, img2}, p1, true, nil); err != nil {
		t.Fatalf("ImagesToPDF: %v", err)
	}
	n, err := PDFPageCount(p1)
	if err != nil || n != 2 {
		t.Fatalf("PageCount=%d err=%v", n, err)
	}
	p2 := filepath.Join(dir, "two.pdf")
	if err := ImagesToPDF([]string{img1}, p2, false, nil); err != nil {
		t.Fatalf("ImagesToPDF orig: %v", err)
	}
	if n, err := PDFPageCount(p2); err != nil || n != 1 {
		t.Fatalf("PageCount2=%d err=%v", n, err)
	}

	// 混合合并：PDF + 图片
	mix := filepath.Join(dir, "mix.pdf")
	if err := PDFMergeMixed([]string{p1, img2}, mix, nil); err != nil {
		t.Fatalf("merge: %v", err)
	}
	if n, err := PDFPageCount(mix); err != nil || n != 3 {
		t.Fatalf("merge pages=%d err=%v", n, err)
	}

	// 拆页
	outDir := filepath.Join(dir, "split")
	files, err := PDFExtractPages(mix, outDir, "1,3")
	if err != nil || len(files) != 2 {
		t.Fatalf("extract: %v files=%v", err, files)
	}
	for _, f := range files {
		if n, err := PDFPageCount(f); err != nil || n != 1 {
			t.Fatalf("extracted %s pages=%d err=%v", f, n, err)
		}
	}

	// 删页
	rm := filepath.Join(dir, "rm.pdf")
	if err := PDFRemovePages(mix, rm, "2"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if n, err := PDFPageCount(rm); err != nil || n != 2 {
		t.Fatalf("rm pages=%d err=%v", n, err)
	}
	if err := PDFRemovePages(mix, rm, "1-3"); err == nil {
		t.Fatal("want refuse removing all")
	}
	if err := PDFRemovePages(mix, rm, ""); err == nil {
		t.Fatal("want empty spec error")
	}
}
func TestImagesToPDFRotate(t *testing.T) {
	dir := t.TempDir()
	img := filepath.Join(dir, "wide.png")
	makePNG(t, img, 400, 200)
	pg, err := loadImagePage(img, false, 90)
	if err != nil {
		t.Fatal(err)
	}
	if pg.pw != 200 || pg.ph != 400 {
		t.Fatalf("rot 90 size=%dx%d", pg.pw, pg.ph)
	}
	pg, err = loadImagePage(img, true, 270)
	if err != nil {
		t.Fatal(err)
	}
	if pg.pw != 200 || pg.ph != 400 {
		t.Fatalf("rot 270 size=%dx%d", pg.pw, pg.ph)
	}
	out := filepath.Join(dir, "rot.pdf")
	if err := ImagesToPDFRot([]string{img}, []int{90}, out, true, nil); err != nil {
		t.Fatalf("ImagesToPDFRot: %v", err)
	}
	if n, err := PDFPageCount(out); err != nil || n != 1 {
		t.Fatalf("pages=%d err=%v", n, err)
	}
	mix := filepath.Join(dir, "mix.pdf")
	if err := PDFMergeMixedRot([]string{img, out}, []int{180, 0}, mix, nil); err != nil {
		t.Fatalf("PDFMergeMixedRot: %v", err)
	}
	if n, err := PDFPageCount(mix); err != nil || n != 2 {
		t.Fatalf("mix pages=%d err=%v", n, err)
	}
	// 像素方向：横图顺时针 90° 后，左上角应是原图左下角
	src := image.NewRGBA(image.Rect(0, 0, 3, 2))
	src.SetRGBA(0, 1, color.RGBA{255, 0, 0, 255})
	rot := flattenRotate(src, 90)
	if got := rot.RGBAAt(0, 0); got.R != 255 || got.G != 0 {
		t.Fatalf("rot90 corner=%v", got)
	}
}
