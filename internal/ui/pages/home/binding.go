package home

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/data/binding"
)

var (
	rodIndicatorX   = binding.NewInt()
	rodIndicatorY   = binding.NewInt()
	rodIndicatorHex = binding.NewString()
	rodCanvasRect   = canvas.NewRectangle(color.Black)

	fishOnIndicatorX   = binding.NewInt()
	fishOnIndicatorY   = binding.NewInt()
	fishOnIndicatorHex = binding.NewString()
	fishOnCanvasRect   = canvas.NewRectangle(color.Black)

	delayBeforeFishOn    = binding.NewInt()
	delayBeforeFishOnStr = binding.NewString()
	clickDelay           = binding.NewInt()
	clickDelayStr        = binding.NewString()

	isAutoClickingRunning = binding.NewBool()

	statusLabel = binding.NewString()

	stopChannel     = make(chan struct{}, 1)
	stopHookChannel = make(chan struct{}, 1)
)

func GetIsAutoClickingRunning() bool {
	val, _ := isAutoClickingRunning.Get()
	return val
}

func setDelayBeforeFishOn(val int) {
	_ = delayBeforeFishOn.Set(val)
	_ = delayBeforeFishOnStr.Set(fmt.Sprintf("%d", val))
}

func GetRodIndicatorX() int {
	val, _ := rodIndicatorX.Get()
	return val
}

func GetRodIndicatorY() int {
	val, _ := rodIndicatorY.Get()
	return val
}

func GetRodIndicatorHex() string {
	val, _ := rodIndicatorHex.Get()
	return val
}

func GetFishOnIndicatorX() int {
	val, _ := fishOnIndicatorX.Get()
	return val
}

func GetFishOnIndicatorY() int {
	val, _ := fishOnIndicatorY.Get()
	return val
}

func GetFishOnIndicatorHex() string {
	val, _ := fishOnIndicatorHex.Get()
	return val
}

func GetDelayBeforeFishOn() int {
	val, _ := delayBeforeFishOn.Get()
	return val
}

func GetClickDelay() int {
	val, _ := clickDelay.Get()
	return val
}
