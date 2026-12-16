package doc

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func pdfConf() *model.Configuration { return model.NewDefaultConfiguration() }

func cleanPdfErr(err error) error {
	if err == nil {
		return nil
	}
	s := strings.TrimSpace(err.Error())
	s = strings.TrimPrefix(s, "pdfcpu: ")
	return fmt.Errorf("%s", s)
}

// PDFPageCount 读 PDF 页数
func PDFPageCount(in string) (int, error) {
	n, err := api.PageCountFile(in)
	if err != nil {
		return 0, cleanPdfErr(err)
	}
	return n, nil
}

// PDFMergeMixed 按顺序合并多个 PDF 与图片（图片自动转成 A4 页面）为一个 PDF。
func PDFMergeMixed(files []string, out string, onStep func(done, total int)) error {
	return PDFMergeMixedRot(files, nil, out, onStep)
}

// PDFMergeMixedRot 同 PDFMergeMixed，可按顺序为图片指定顺时针旋转角度（0/90/180/270）。
func PDFMergeMixedRot(files []string, rots []int, out string, onStep func(done, total int)) error {
	if len(files) == 0 {
		return fmt.Errorf("没有文件")
	}
	tmpDir, err := os.MkdirTemp("", "ftpdf-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	pdfs := make([]string, 0, len(files))
	for i, f := range files {
		if strings.EqualFold(filepath.Ext(f), ".pdf") {
			pdfs = append(pdfs, f)
		} else {
			rot := 0
			if i < len(rots) {
				rot = rots[i]
			}
			tp := filepath.Join(tmpDir, fmt.Sprintf("img%04d.pdf", i))
			if err := ImagesToPDFRot([]string{f}, []int{rot}, tp, true, nil); err != nil {
				return err
			}
			pdfs = append(pdfs, tp)
		}
		if onStep != nil {
			onStep(i+1, len(files)+1)
		}
	}
	if len(pdfs) == 1 {
		if err := copyFile(pdfs[0], out); err != nil {
			return fmt.Errorf("写文件失败：%v", err)
		}
		if onStep != nil {
			onStep(len(files)+1, len(files)+1)
		}
		return nil
	}
	if err := api.MergeCreateFile(pdfs, out, false, pdfConf()); err != nil {
		return cleanPdfErr(err)
	}
	if onStep != nil {
		onStep(len(files)+1, len(files)+1)
	}
	return nil
}

// PDFExtractPages 把 in 里选中的页拆成单独的 PDF 放进 outDir，返回生成的文件列表。
func PDFExtractPages(in, outDir, spec string) ([]string, error) {
	total, err := PDFPageCount(in)
	if err != nil {
		return nil, err
	}
	pages, all, err := ParsePagesSpec(spec, total)
	if err != nil {
		return nil, err
	}
	if all {
		pages = make([]int, total)
		for i := range pages {
			pages[i] = i + 1
		}
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("建不了输出文件夹：%v", err)
	}
	if err := api.ExtractPagesFile(in, outDir, PageSpecStrings(pages), pdfConf()); err != nil {
		return nil, cleanPdfErr(err)
	}
	ents, err := os.ReadDir(outDir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range ents {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".pdf") {
			files = append(files, filepath.Join(outDir, e.Name()))
		}
	}
	sort.Strings(files)
	return files, nil
}

// PDFRemovePages 把 in 里选中的页删掉，写到 out。
func PDFRemovePages(in, out, spec string) error {
	total, err := PDFPageCount(in)
	if err != nil {
		return err
	}
	pages, all, err := ParsePagesSpec(spec, total)
	if err != nil {
		return err
	}
	if all || len(pages) == 0 {
		return fmt.Errorf("请填写要删除的页码，例如 2 或 1,3-5")
	}
	if len(pages) >= total {
		return fmt.Errorf("不能删除全部 %d 页，至少保留一页", total)
	}
	if err := api.RemovePagesFile(in, out, PageSpecStrings(pages), pdfConf()); err != nil {
		return cleanPdfErr(err)
	}
	return nil
}
