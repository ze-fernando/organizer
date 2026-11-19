package mover

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ze-fernando/organizer/internal/config"
)

var (
	renameFunc = os.Rename
	statFunc   = os.Lstat
	copyFunc   = io.Copy
)

func Move(filePath string, cfg *config.Config) error {
	info, err := statFunc(filePath)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("cannot move directory: %s", filePath)
	}
	if !info.Mode().IsRegular() {
		return nil
	}

	destDir, environment := cfg.DestinationForFile(filePath)
	if destDir == "" || filepath.Clean(filepath.Dir(filePath)) == filepath.Clean(destDir) {
		return nil
	}

	if err := createDestination(destDir, environment); err != nil {
		return err
	}

	destPath, err := resolveDestinationPath(destDir, filepath.Base(filePath))
	if err != nil {
		return err
	}

	if err := renameFunc(filePath, destPath); err != nil {
		if environment {
			return err
		}
		return copyAndDelete(filePath, destPath)
	}

	return nil
}

func createDestination(path string, private bool) error {
	if !private {
		return os.MkdirAll(path, 0755)
	}
	if err := os.MkdirAll(path, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("environment destination must be a private directory: %s", path)
	}
	return nil
}

func resolveDestinationPath(destDir, filename string) (string, error) {
	target := filepath.Join(destDir, filename)
	if _, err := statFunc(target); os.IsNotExist(err) {
		return target, nil
	} else if err != nil {
		return "", err
	}

	ext := filepath.Ext(filename)
	stem := strings.TrimSuffix(filename, ext)

	for i := 1; ; i++ {
		candidate := filepath.Join(destDir, fmt.Sprintf("%s(%d)%s", stem, i, ext))
		if _, err := statFunc(candidate); os.IsNotExist(err) {
			return candidate, nil
		} else if err != nil {
			return "", err
		}
	}
}

func copyAndDelete(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	info, err := srcFile.Stat()
	if err != nil {
		return err
	}
	dstFile, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}

	_, copyErr := copyFunc(dstFile, srcFile)
	if copyErr == nil {
		copyErr = dstFile.Chmod(info.Mode().Perm())
	}
	closeErr := dstFile.Close()
	if copyErr != nil {
		_ = os.Remove(dst)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(dst)
		return closeErr
	}

	return os.Remove(src)
}
