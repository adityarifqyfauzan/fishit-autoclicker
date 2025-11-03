package home

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
)

type HomePage struct {
	Content fyne.CanvasObject
}

func NewPage(w fyne.Window) *HomePage {
	isAutoClickingRunning.Set(false)
	delayBeforeFishOn.Set(4)
	delayBeforeFishOnStr.Set("4")
	clickDelay.Set(200)
	clickDelayStr.Set("200")
	statusLabel.Set("Idle")

	handler := &Handler{w: w}
	widget := &Widget{h: handler}

	rodCanvasRect := widget.rodCanvasRectWidget()
	rodCanvasRect.Resize(fyne.NewSize(50, 50))
	fishOnCanvasRect := widget.fishOnCanvasRectWidget()
	fishOnCanvasRect.Resize(fyne.NewSize(50, 50))

	obj := container.New(
		layout.NewGridLayout(1),
		container.NewVBox(
			container.New(
				layout.NewGridLayout(2),
				widget.rodCanvasRectWidget(),
				widget.rodIndicatorButton(),
			),
			container.New(
				layout.NewGridLayout(2),
				widget.fishOnCanvasRectWidget(),
				widget.fishOnIndicatorButton(),
			),
			widget.setValueForm(),
			widget.startButton(),
			widget.stopButton(),
			widget.statusLabelContainer(),
		),
	)
	return &HomePage{
		Content: obj,
	}
}
