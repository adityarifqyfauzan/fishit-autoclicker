package aboutus

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type AboutPage struct {
	Content fyne.CanvasObject
}

func NewPage() *AboutPage {
	obj := container.New(
		layout.NewGridLayout(1),
		container.NewVBox(
			widget.NewLabel("FishIt Autoclicker\n\nVersion: 1.0.0\n\nDeveloped by Aditya Rifqy Fauzan"),
		),
	)
	return &AboutPage{
		Content: obj,
	}
}
