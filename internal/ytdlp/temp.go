package ytdlp

import (
	"os"
	"path/filepath"
)

func TempDir(folder string) (string, error) {
	folder, err := filepath.Abs(folder)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(folder, 0755); err != nil {
		return "", err
	}
	return os.MkdirTemp(folder, ".vdl-*")
}
