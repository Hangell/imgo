package ui

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"imgo/internal/models"
	"imgo/internal/processor"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func BuildMainWindow(a fyne.App) {
	w := a.NewWindow("ImGO")

	var sourcePath string
	var targetDir string

	sourceValue := widget.NewLabel("Nenhuma origem selecionada")
	targetValue := widget.NewLabel("Nenhum destino selecionado")
	status := widget.NewLabel("Pronto")

	width := widget.NewEntry()
	width.SetText("1380")
	width.SetPlaceHolder("Ex.: 1380")

	height := widget.NewEntry()
	height.SetText("768")
	height.SetPlaceHolder("Ex.: 768")

	quality := widget.NewSlider(1, 100)
	quality.Value = 90
	quality.Step = 1
	qualityLabel := widget.NewLabel("90")
	quality.OnChanged = func(v float64) {
		qualityLabel.SetText(fmt.Sprintf("%.0f", v))
	}

	formats := widget.NewRadioGroup([]string{"JPG", "PNG", "WEBP"}, func(string) {})
	formats.Horizontal = true
	formats.SetSelected("PNG")

	progress := widget.NewProgressBar()
	progress.Hide()

	imageFilter := storage.NewExtensionFileFilter([]string{".jpg", ".jpeg", ".png", ".webp", ".bmp", ".gif"})

	selectFile := widget.NewButtonWithIcon("Arquivo", theme.FileImageIcon(), func() {
		picker := dialog.NewFileOpen(func(file fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if file == nil {
				return
			}
			defer file.Close()

			sourcePath = file.URI().Path()
			sourceValue.SetText(sourcePath)
			status.SetText("Arquivo selecionado")
		}, w)
		picker.SetFilter(imageFilter)
		picker.Show()
	})

	selectFolder := widget.NewButtonWithIcon("Pasta", theme.FolderOpenIcon(), func() {
		dialog.NewFolderOpen(func(folder fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if folder == nil {
				return
			}

			sourcePath = folder.Path()
			sourceValue.SetText(sourcePath)
			status.SetText("Pasta origem selecionada")
		}, w).Show()
	})

	selectTarget := widget.NewButtonWithIcon("Selecionar", theme.FolderNewIcon(), func() {
		dialog.NewFolderOpen(func(folder fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if folder == nil {
				return
			}

			targetDir = folder.Path()
			targetValue.SetText(targetDir)
			status.SetText("Pasta destino selecionada")
		}, w).Show()
	})

	start := widget.NewButtonWithIcon("Iniciar Conversao", theme.MediaPlayIcon(), nil)
	start.OnTapped = func() {
		cfg, err := buildConfig(sourcePath, targetDir, width.Text, height.Text, formats.Selected, int(quality.Value))
		if err != nil {
			dialog.ShowError(err, w)
			return
		}

		start.Disable()
		selectFile.Disable()
		selectFolder.Disable()
		selectTarget.Disable()
		progress.SetValue(0)
		progress.Show()
		status.SetText("Convertendo...")

		go func() {
			err := processor.ProcessImages(context.Background(), cfg, func(p processor.Progress) {
				fyne.Do(func() {
					progress.SetValue(float64(p.Current) / float64(p.Total))
					status.SetText(fmt.Sprintf("%d/%d - %s", p.Current, p.Total, filepath.Base(p.File)))
				})
			})

			fyne.Do(func() {
				start.Enable()
				selectFile.Enable()
				selectFolder.Enable()
				selectTarget.Enable()

				if err != nil {
					status.SetText("Conversao finalizada com erro")
					dialog.ShowError(err, w)
					return
				}

				progress.SetValue(1)
				status.SetText("Conversao concluida")
				dialog.ShowInformation("ImGO", "Conversao concluida com sucesso.", w)
			})
		}()
	}

	content := container.NewVBox(
		widget.NewLabel("Origem"),
		container.NewGridWithColumns(2, selectFile, selectFolder),
		sourceValue,

		widget.NewLabel("Pasta Destino"),
		selectTarget,
		targetValue,

		container.NewGridWithColumns(2,
			container.NewVBox(widget.NewLabel("Largura"), width),
			container.NewVBox(widget.NewLabel("Altura"), height),
		),

		widget.NewLabel("Formato"),
		formats,

		container.NewBorder(nil, nil, widget.NewLabel("Qualidade"), qualityLabel, quality),
		progress,
		status,
		start,
	)

	w.SetContent(container.NewPadded(content))
	w.Resize(fyne.NewSize(540, 620))
	w.Show()
}

func buildConfig(sourcePath string, targetDir string, widthText string, heightText string, format string, quality int) (models.ResizeConfig, error) {
	width, err := parseSize(widthText, "largura")
	if err != nil {
		return models.ResizeConfig{}, err
	}

	height, err := parseSize(heightText, "altura")
	if err != nil {
		return models.ResizeConfig{}, err
	}

	if width <= 0 && height <= 0 {
		return models.ResizeConfig{}, fmt.Errorf("informe largura ou altura")
	}

	format = strings.ToUpper(strings.TrimSpace(format))
	if format == "" {
		return models.ResizeConfig{}, fmt.Errorf("selecione um formato")
	}

	return models.ResizeConfig{
		SourcePath: strings.TrimSpace(sourcePath),
		SourceDir:  strings.TrimSpace(sourcePath),
		TargetDir:  strings.TrimSpace(targetDir),
		Width:      width,
		Height:     height,
		Format:     format,
		Quality:    quality,
	}, nil
}

func parseSize(value string, field string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}

	size, err := strconv.Atoi(value)
	if err != nil || size < 0 {
		return 0, fmt.Errorf("%s invalida", field)
	}

	return size, nil
}
