package home

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type Widget struct {
	h *Handler
}

func (w *Widget) rodCanvasRectWidget() *canvas.Rectangle {
	return rodCanvasRect
}

func (w *Widget) fishOnCanvasRectWidget() *canvas.Rectangle {
	return fishOnCanvasRect
}

func (w *Widget) statusLabelContainer() *fyne.Container {
	return container.New(
		layout.NewCenterLayout(),
		widget.NewLabelWithData(statusLabel),
	)
}

func (w *Widget) rodIndicatorButton() *widget.Button {
	return widget.NewButton("Set Rod Indicator", w.h.setRodIndicatorHandler)
}

func (w *Widget) fishOnIndicatorButton() *widget.Button {
	return widget.NewButton("Set Fish On Indicator", w.h.setFishOnIndicatorHandler)
}

func (w *Widget) startButton() *widget.Button {
	btn := widget.NewButton("Start", w.h.startHandler)
	isAutoClickingRunning.AddListener(binding.NewDataListener(w.h.startButtonEventHandler(btn)))
	return btn
}

func (w *Widget) stopButton() *widget.Button {
	btn := widget.NewButton("Stop", w.h.stopHandler)
	isAutoClickingRunning.AddListener(binding.NewDataListener(w.h.stopButtonEventHandler(btn)))
	return btn
}

func (w *Widget) setDelayBeforeFishOnEntryWidget() *widget.Entry {
	delayBeforeFishOnEntry := widget.NewEntryWithData(delayBeforeFishOnStr)
	delayBeforeFishOnEntry.OnChanged = w.h.numberOnlyOnChangeDelayBeforeFishOnHandler
	isAutoClickingRunning.AddListener(binding.NewDataListener(w.h.disableWhenAutoClickingRunningHandler(delayBeforeFishOnEntry)))

	return delayBeforeFishOnEntry
}

func (w *Widget) setClickDelayEntryWidget() *widget.Entry {
	clickDelayEntry := widget.NewEntryWithData(clickDelayStr)
	clickDelayEntry.OnChanged = w.h.onChangeClickDelayEntryHandler
	isAutoClickingRunning.AddListener(binding.NewDataListener(w.h.disableWhenAutoClickingRunningHandler(clickDelayEntry)))

	return clickDelayEntry
}

func (w *Widget) setValueForm() *widget.Form {
	return &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Delay Before Fish On (s):", Widget: w.setDelayBeforeFishOnEntryWidget()},
			{Text: "Click Delay (ms):", Widget: w.setClickDelayEntryWidget()},
		},
	}
}
