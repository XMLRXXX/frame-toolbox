package doc

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// PDFToImages 用 pdftoppm 把 PDF 的指定页导出成 PNG/JPG，输出到 outDir。
// pageSpec 为空表示全部页；返回生成的文件（按页码升序，已改名为「第N页.ext」）。
func PDFToImages(exe, inPDF, outDir, prefix, pageSpec string, dpi int, format string, onPage func(done, total int)) ([]string, error) {
	total, err := PDFPageCount(inPDF)
	if err != nil {
		return nil, err
	}
	pages, all, err := ParsePagesSpec(pageSpec, total)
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
	ext := ".png"
	if format == "jpg" {
		ext = ".jpg"
	}
	done := 0
	for _, rg := range pageRanges(pages) {
		args := []string{"-r", strconv.Itoa(dpi)}
		if format == "jpg" {
			args = append(args, "-jpeg")
		} else {
			args = append(args, "-png")
		}
		args = append(args, "-f", strconv.Itoa(rg[0]), "-l", strconv.Itoa(rg[1]), inPDF, filepath.Join(outDir, prefix))
		cmd := exec.Command(exe, args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			msg := strings.TrimSpace(string(out))
			if msg == "" {
				msg = err.Error()
			}
			r := []rune(msg)
			if len(r) > 160 {
				msg = string(r[:160]) + "…"
			}
			return nil, fmt.Errorf("PDF 渲染失败：%s", msg)
		}
		done += rg[1] - rg[0] + 1
		if onPage != nil {
			onPage(done, len(pages))
		}
	}

	// pdftoppm 输出名形如 prefix-01.png / prefix-1.png，统一改名成「第N页.png」
	ents, _ := os.ReadDir(outDir)
	type hit struct {
		num  int
		path string
	}
	var got []hit
	want := map[int]bool{}
	for _, p := range pages {
		want[p] = true
	}
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, prefix+"-") {
			continue
		}
		e2 := strings.ToLower(filepath.Ext(name))
		if e2 != ".png" && e2 != ".jpg" && e2 != ".jpeg" {
			continue
		}
		numStr := strings.TrimSuffix(strings.TrimPrefix(name, prefix+"-"), filepath.Ext(name))
		n, err := strconv.Atoi(numStr)
		if err != nil || !want[n] {
			continue
		}
		got = append(got, hit{n, filepath.Join(outDir, name)})
	}
	sort.Slice(got, func(i, j int) bool { return got[i].num < got[j].num })
	files := make([]string, 0, len(got))
	for _, h := range got {
		dst := filepath.Join(outDir, fmt.Sprintf("第%d页%s", h.num, ext))
		if h.path != dst {
			_ = os.Remove(dst)
			if err := os.Rename(h.path, dst); err == nil {
				files = append(files, dst)
				continue
			}
		}
		files = append(files, h.path)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("没有生成任何图片")
	}
	return files, nil
}