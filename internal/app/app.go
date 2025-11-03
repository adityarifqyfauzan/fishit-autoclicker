package app

import (
	"os"

	"github.com/adityarifqyfauzan/fishit-autoclicker/assets"
	"github.com/adityarifqyfauzan/fishit-autoclicker/internal/state"
	"github.com/adityarifqyfauzan/fishit-autoclicker/internal/ui"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func Run() {
	a := app.New()
	a.SetIcon(assets.Icon)
	w := a.NewWindow(os.Getenv("APP_NAME"))
	s := state.NewStore()

	mainUI := ui.New(s, w)

	w.SetContent(mainUI.Content)
	w.Resize(fyne.NewSize(400, 280))
	w.CenterOnScreen()
	w.FixedSize()
	w.SetMaster()
	w.ShowAndRun()
}
