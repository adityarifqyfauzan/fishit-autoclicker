package assets

import (
	"os"

	"fyne.io/fyne/v2"
)

var (
	Icon = fyne.NewStaticResource("app-icon", mustLoad("assets/icons/icon.png"))
)

func mustLoad(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return data
}
