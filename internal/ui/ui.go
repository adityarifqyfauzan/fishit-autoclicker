package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"github.com/adityarifqyfauzan/fishit-autoclicker/internal/state"
	"github.com/adityarifqyfauzan/fishit-autoclicker/internal/ui/pages/aboutus"
	"github.com/adityarifqyfauzan/fishit-autoclicker/internal/ui/pages/home"
)

type AppUI struct {
	Content *container.AppTabs
}

func New(state *state.Store, w fyne.Window) *AppUI {
	homePage := home.NewPage(w)
	aboutPage := aboutus.NewPage()

	tabs := container.NewAppTabs(
		container.NewTabItem("Setting", homePage.Content),
		container.NewTabItem("About", aboutPage.Content),
	)

	return &AppUI{
		Content: tabs,
	}
}
