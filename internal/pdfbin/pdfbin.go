// Package pdfbin 内嵌 PDF 转图片用的 pdftoppm 运行时（poppler，GPL）。
// poppler.dll 依赖的 30 多个 DLL 打成一个 zip 嵌进 exe，首次使用时解压到数据目录。
package pdfbin

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

//go:embed bin/poppler.zip
var bundle []byte

var (
	mu      sync.Mutex
	exePath string
	exeErr  error
	done    bool
)

// Ensure 把内置的 poppler 解压到 baseDir 并返回 pdftoppm.exe 的路径。
func Ensure(baseDir string) (string, error) {
	mu.Lock()
	defer mu.Unlock()
	if done {
		return exePath, exeErr
	}
	dir := filepath.Join(baseDir, "poppler-26.09")
	exe := filepath.Join(dir, "pdftoppm.exe")
	if _, err := os.Stat(exe); err != nil {
		if err := extract(dir); err != nil {
			exeErr = fmt.Errorf("释放 PDF 渲染组件失败：%v", err)
			done = true
			return "", exeErr
		}
	}
	if _, err := os.Stat(exe); err != nil {
		exeErr = fmt.Errorf("PDF 渲染组件不完整")
		done = true
		return "", exeErr
	}
	exePath = exe
	done = true
	return exePath, nil
}

func extract(dir string) error {
	zr, err := zip.NewReader(bytes.NewReader(bundle), int64(len(bundle)))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range zr.File {
		name := filepath.Base(f.Name)
		if name == "" || name == "." || name == "/" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		data, rerr := io.ReadAll(rc)
		rc.Close()
		if rerr != nil {
			return rerr
		}
		dst := filepath.Join(dir, name)
		tmp := dst + ".part"
		if err := os.WriteFile(tmp, data, 0o755); err != nil {
			return err
		}
		_ = os.Remove(dst)
		if err := os.Rename(tmp, dst); err != nil {
			return err
		}
	}
	return nil
}