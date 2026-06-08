package processor

import (
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"imgo/internal/models"

	"github.com/chai2010/webp"
	"github.com/nfnt/resize"
	"golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

func ResizeImage(inputPath string, outputPath string, cfg models.ResizeConfig) error {
	if cfg.Width <= 0 && cfg.Height <= 0 {
		return fmt.Errorf("informe largura ou altura")
	}

	src, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("erro ao abrir imagem: %w", err)
	}
	defer src.Close()

	img, _, err := image.Decode(src)
	if err != nil {
		return fmt.Errorf("erro ao decodificar imagem: %w", err)
	}

	resized := resize.Resize(uint(cfg.Width), uint(cfg.Height), img, resize.Lanczos3)

	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("erro ao criar pasta destino: %w", err)
	}

	dst, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("erro ao criar arquivo destino: %w", err)
	}
	defer dst.Close()

	switch strings.ToUpper(cfg.Format) {
	case "JPG", "JPEG":
		return jpeg.Encode(dst, resized, &jpeg.Options{Quality: normalizeQuality(cfg.Quality)})
	case "PNG":
		encoder := png.Encoder{CompressionLevel: png.BestCompression}
		return encoder.Encode(dst, resized)
	case "WEBP":
		return webp.Encode(dst, resized, &webp.Options{Quality: float32(normalizeQuality(cfg.Quality))})
	case "GIF":
		return gif.Encode(dst, resized, nil)
	case "BMP":
		return bmp.Encode(dst, resized)
	default:
		return fmt.Errorf("formato nao suportado: %s", cfg.Format)
	}
}

func normalizeQuality(quality int) int {
	if quality <= 0 {
		return 90
	}
	if quality > 100 {
		return 100
	}
	return quality
}
