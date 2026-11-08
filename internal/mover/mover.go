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
	statFunc   = os.Stat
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

	ext := strings.ToLower(filepath.Ext(filePath))
	destDir := cfg.GetDestination(ext)

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}

	destPath, err := resolveDestinationPath(destDir, filepath.Base(filePath))
	if err != nil {
		return err
	}

	if err := renameFunc(filePath, destPath); err != nil {
		return copyAndDelete(filePath, destPath)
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

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}

	_, copyErr := copyFunc(dstFile, srcFile)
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
