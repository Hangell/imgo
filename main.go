package main

import (
	"imgo/internal/ui"

	"fyne.io/fyne/v2/app"
)

func main() {
	a := app.New()

	ui.BuildMainWindow(a)

	a.Run()
}
