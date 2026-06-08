package processor

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

var supportedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
	".bmp":  true,
	".gif":  true,
}

func ScanImages(sourcePath string) ([]string, error) {
	sourcePath = strings.TrimSpace(sourcePath)
	if sourcePath == "" {
		return nil, fmt.Errorf("selecione uma origem")
	}

	info, err := os.Stat(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("origem invalida: %w", err)
	}

	if !info.IsDir() {
		if !isSupportedImage(sourcePath) {
			return nil, fmt.Errorf("arquivo nao suportado: %s", filepath.Base(sourcePath))
		}

		return []string{sourcePath}, nil
	}

	var images []string
	err = filepath.WalkDir(sourcePath, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() || !isSupportedImage(path) {
			return nil
		}

		images = append(images, path)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar imagens: %w", err)
	}

	if len(images) == 0 {
		return nil, fmt.Errorf("nenhuma imagem suportada encontrada")
	}

	return images, nil
}

func isSupportedImage(path string) bool {
	return supportedExtensions[strings.ToLower(filepath.Ext(path))]
}
