package home

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/adityarifqyfauzan/fishit-autoclicker/internal/helper"
	"github.com/go-vgo/robotgo"
	hook "github.com/robotn/gohook"
)

type Handler struct {
	w fyne.Window
}

func NewHandler(w fyne.Window) *Handler {
	return &Handler{w: w}
}

func (h *Handler) setRodIndicatorHandler() {
	evChan := hook.Start()
	defer hook.End()
	for ev := range evChan {
		if ev.Kind == hook.KeyDown && ev.Keycode == hook.Keycode["enter"] {
			getX, getY := robotgo.Location()
			rodIndicatorX.Set(getX)
			rodIndicatorY.Set(getY)
			hex := robotgo.GetPixelColor(getX, getY)
			rodIndicatorHex.Set(hex)
			break
		}
	}
	rodCanvasRect.FillColor = helper.ParseHexColor(GetRodIndicatorHex())
	rodCanvasRect.Refresh()
	fmt.Printf("rod indicator: (x: %d) (y: %d) (hex: %s)\n", GetRodIndicatorX(), GetRodIndicatorY(), GetRodIndicatorHex())
}

func (h *Handler) setFishOnIndicatorHandler() {
	getX, getY := helper.GetCursorCoordinates()
	fishOnIndicatorX.Set(getX)
	fishOnIndicatorY.Set(getY)
	hex := robotgo.GetPixelColor(getX, getY)
	fishOnIndicatorHex.Set(hex)
	fishOnCanvasRect.FillColor = helper.ParseHexColor(GetFishOnIndicatorHex())
	fishOnCanvasRect.Refresh()
	fmt.Printf("fish on indicator: (x: %d) (y: %d) (hex: %s)\n", GetFishOnIndicatorX(), GetFishOnIndicatorY(), GetFishOnIndicatorHex())
}

func (h *Handler) startHandler() {
	if GetRodIndicatorX() == 0 && GetRodIndicatorY() == 0 && GetRodIndicatorHex() == "" {
		// show popup notification to set rod indicator first
		dialog.ShowInformation("Indicator Not Set", "Please set Rod Indicator first!", h.w)
		fmt.Println("Please set Rod Indicator first!")
		return
	}
	if GetFishOnIndicatorX() == 0 && GetFishOnIndicatorY() == 0 && GetFishOnIndicatorHex() == "" {
		// show popup notification to set fish on indicator first
		dialog.ShowInformation("Indicator Not Set", "Please set Fish On Indicator first!", h.w)
		fmt.Println("Please set Fish On Indicator first!")
		return
	}

	if GetClickDelay() <= 0 {
		clickDelay.Set(200)
	}

	if GetDelayBeforeFishOn() <= 0 {
		delayBeforeFishOn.Set(4)
	}

	fmt.Println("Robotic angler started...")
	isAutoClickingRunning.Set(true)
	go func() {
		isRodReleased := false
		for {
			select {
			case <-stopChannel:
				return
			default:
				isFishOn := false
				if isRodReleased {
					isDetected := false
					counterTicker := time.Duration(0)
					delayClickTicker := time.NewTicker(time.Millisecond * time.Duration(GetClickDelay()))
					defer delayClickTicker.Stop()

					for range delayClickTicker.C {
						if !isDetected && counterTicker > time.Second*time.Duration(GetDelayBeforeFishOn()) {
							isRodReleased = false
							fmt.Println("Breaking from wait for fish on due to timeout")
							break
						}

						isFirstClick := true
						if isFishOn {
							if isFirstClick {
								robotgo.MilliSleep(GetClickDelay())
								isFirstClick = false
							}

							robotgo.Click("left", false)
							getCurrentFishOnColor := robotgo.GetPixelColor(GetFishOnIndicatorX(), GetFishOnIndicatorY())

							if getCurrentFishOnColor != GetFishOnIndicatorHex() {
								robotgo.Click("left", true)
								isRodReleased = false
								fmt.Println("Fish caught, waiting for rod release...")
								break
							}
						}

						detectFishOnIndicatorColor := robotgo.GetPixelColor(GetFishOnIndicatorX(), GetFishOnIndicatorY())
						if detectFishOnIndicatorColor == GetFishOnIndicatorHex() {
							isFishOn = true
							isDetected = true
							fmt.Println("FISH ON!!!!!")
						}

						counterTicker += time.Millisecond * time.Duration(GetClickDelay())
					}
				}

				// rare condition where delay before fish on is too long but fish on is detected before rod is released
				getCurrentFishOnColor := robotgo.GetPixelColor(GetFishOnIndicatorX(), GetFishOnIndicatorY())
				if !isRodReleased && getCurrentFishOnColor == GetFishOnIndicatorHex() {
					isFishOn = true
					isRodReleased = true
				}

				detectRodIndicatorColor := robotgo.GetPixelColor(GetRodIndicatorX(), GetRodIndicatorY())
				if detectRodIndicatorColor == GetRodIndicatorHex() {
					// Rod indicator color is matched
					isRodReleased = true
					robotgo.Toggle("left", "up")
					fmt.Println("Rod released, waiting for fish on...")
				}

				robotgo.Toggle("left", "down")
			}
		}
	}()
}

// TODO: need to consider about this
// hook to listen for F6 key to stop auto-clicker
// if F6 key is pressed, then stop the auto-clicker
// but the problem is if the process is sent to background for a long time,
// the OS will detect it as suspicious behavior like a key logger.
// you will get warning from OS with message: win_hook_event_proc [636]: SetWindowsHookEx() failed! (0X486)
func (h *Handler) forceStopHandler() {
	// clear any previous stopHookChannel signals before starting new hook
	select {
	case <-stopHookChannel:
	default:
	}

	time.Sleep(1 * time.Second) // Give some time for the hook to start
	evChan := hook.Start()
	isHookFirstRun := true

	for ev := range evChan {
		if isHookFirstRun {
			fmt.Println("Hook running...")
			isHookFirstRun = false
			continue
		}
		select {
		case <-stopHookChannel:
			fmt.Println("Hook stopped")
			hook.End()
			return
		default:
			if ev.Kind == hook.KeyDown && ev.Keycode == hook.Keycode["f6"] {
				fmt.Println("Hook detected stop key (F6), stopping auto-clicker...")
				select {
				case stopChannel <- struct{}{}:
					fmt.Println("Auto-clicker stopped")
					isAutoClickingRunning.Set(false)
				default:
					fmt.Println("Stop signal already sent")
					isAutoClickingRunning.Set(false)
				}
				hook.End()
				return
			}
		}
	}
}

func (h *Handler) stopHandler() {
	select {
	case stopChannel <- struct{}{}:
		fmt.Println("Auto-clicker stopped")
		isAutoClickingRunning.Set(false)
	default:
		fmt.Println("Stop signal already sent")
		isAutoClickingRunning.Set(false)
	}
}

func (h *Handler) numberOnlyOnChangeDelayBeforeFishOnHandler(s string) {
	numberOnly := regexp.MustCompile(`^[0-9]*$`)
	if numberOnly.MatchString(s) {
		if s == "" {
			setDelayBeforeFishOn(4)
		} else {
			val := 0
			val, _ = strconv.Atoi(s)
			setDelayBeforeFishOn(val)
		}
	} else {
		// revert to previous valid value
		val, _ := delayBeforeFishOn.Get()
		_ = delayBeforeFishOnStr.Set(strconv.Itoa(val))
	}
	fmt.Println("Delay Before Fish On (s):", GetDelayBeforeFishOn())
}

func (h *Handler) onChangeClickDelayEntryHandler(s string) {
	numberOnly := regexp.MustCompile(`^[0-9]*$`)
	if numberOnly.MatchString(s) {
		if s == "" {
			_ = clickDelay.Set(200)
			_ = clickDelayStr.Set("200")
		} else {
			val := 0
			val, _ = strconv.Atoi(s)
			_ = clickDelay.Set(val)
			_ = clickDelayStr.Set(s)
		}
	} else {
		// revert to previous valid value
		val, _ := clickDelay.Get()
		_ = clickDelayStr.Set(strconv.Itoa(val))
	}
	fmt.Println("Click Delay (ms):", GetClickDelay())
}

func (h *Handler) disableWhenAutoClickingRunningHandler(entry *widget.Entry) func() {
	return func() {
		if GetIsAutoClickingRunning() {
			entry.Disable()
		} else {
			entry.Enable()
		}
	}
}

func (h *Handler) startButtonEventHandler(btn *widget.Button) func() {
	return func() {
		if !GetIsAutoClickingRunning() {
			btn.SetText("Start")
			btn.Enable()
		} else {
			btn.SetText("Running...")
			btn.Disable()
		}
	}
}

func (h *Handler) stopButtonEventHandler(btn *widget.Button) func() {
	return func() {
		if GetIsAutoClickingRunning() {
			btn.Enable()
		} else {
			btn.Disable()
		}
	}
}
