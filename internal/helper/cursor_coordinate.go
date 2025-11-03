package helper

import (
	"github.com/go-vgo/robotgo"
	hook "github.com/robotn/gohook"
)

func GetCursorCoordinates() (int, int) {
	x, y := 0, 0
	evChan := hook.Start()
	defer hook.End()

	for ev := range evChan {
		if ev.Kind == hook.MouseDown && ev.Button == 1 {
			getX, getY := robotgo.Location()
			x, y = getX, getY
			break
		}
	}
	return x, y
}
