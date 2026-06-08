package processor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"imgo/internal/models"
)

type Progress struct {
	Current int
	Total   int
	File    string
	Err     error
}

func ProcessImages(ctx context.Context, cfg models.ResizeConfig, progress func(Progress)) error {
	if cfg.SourcePath == "" {
		cfg.SourcePath = cfg.SourceDir
	}

	files, err := ScanImages(cfg.SourcePath)
	if err != nil {
		return err
	}

	if strings.TrimSpace(cfg.TargetDir) == "" {
		return fmt.Errorf("selecione uma pasta destino")
	}

	if err := os.MkdirAll(cfg.TargetDir, 0755); err != nil {
		return fmt.Errorf("erro ao criar pasta destino: %w", err)
	}

	sourceRoot := cfg.SourcePath
	if info, err := os.Stat(cfg.SourcePath); err == nil && !info.IsDir() {
		sourceRoot = filepath.Dir(cfg.SourcePath)
	}

	var failed int
	for i, file := range files {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		outPath := buildOutputPath(sourceRoot, cfg.TargetDir, file, cfg.Format)
		err := ResizeImage(file, outPath, cfg)
		if err != nil {
			failed++
		}

		if progress != nil {
			progress(Progress{
				Current: i + 1,
				Total:   len(files),
				File:    file,
				Err:     err,
			})
		}
	}

	if failed > 0 {
		return fmt.Errorf("%d de %d imagem(ns) falharam", failed, len(files))
	}

	return nil
}

func buildOutputPath(sourceRoot string, targetDir string, inputPath string, format string) string {
	rel, err := filepath.Rel(sourceRoot, inputPath)
	if err != nil || strings.HasPrefix(rel, "..") {
		rel = filepath.Base(inputPath)
	}

	ext := "." + strings.ToLower(format)
	if ext == ".jpeg" {
		ext = ".jpg"
	}

	base := strings.TrimSuffix(rel, filepath.Ext(rel)) + ext
	return filepath.Join(targetDir, base)
}
