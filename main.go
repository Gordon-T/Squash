package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/validation"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var droppedFile fyne.URI
var dropped bool = false
var codec int
var fps int
var resolution int
var filesize numEntry

type numEntry struct {
	widget.Entry
}

func newNumEntry() *numEntry {
	e := &numEntry{}
	e.ExtendBaseWidget(e)
	e.Validator = validation.NewRegexp(`\d`, "Must contain a number")
	return e
}

func main() {
	a := app.New()
	w := a.NewWindow("CompressCord")
	w.SetFixedSize(true)
	w.Resize(fyne.NewSize(650, 600))

	// ----------Main gui----------

	lSelected := widget.NewLabel("")

	// Codec selection
	l1 := widget.NewLabel("Video Encoder")
	sCodecs := widget.NewRadioGroup([]string{"x264/AVC", "x265/HEVC", "AV1", "NVENC x264", "NVENC x265"}, func(s string) {
		switch s {
		case "x264/AVC":
			codec = 0
		case "x265/HEVC":
			codec = 1
		case "AV1":
			codec = 2
		case "NVENC x264":
			codec = 3
		case "NVENC x265":
			codec = 4
		}
		fmt.Println(codec)
	})
	sCodecs.Horizontal = true
	sCodecs.SetSelected("x264/AVC")

	// Framerate selection
	l2 := widget.NewLabel("Framerate")
	fpsSelection := widget.NewSelect([]string{"Keep Original", "30", "60"}, func(s string) {
		switch s {
		case "Keep Original":
			fps = 0
		case "30":
			fps = 1
		case "60":
			fps = 2
		}
		fmt.Println(fps)
	})
	fpsSelection.SetSelectedIndex(0)

	// Resolution selection
	l3 := widget.NewLabel("Resolution")
	resSelection := widget.NewSelect([]string{"Keep Original", "480p", "720p", "1080p", "1440p", "2160p"}, func(s string) {
		switch s {
		case "Keep Original":
			resolution = 0
		case "480p":
			resolution = 1
		case "720p":
			resolution = 3
		case "1080p":
			resolution = 4
		case "1440p":
			resolution = 4
		case "2160p":
			resolution = 4
		}
		fmt.Println(resolution)
	})
	resSelection.SetSelectedIndex(0)

	// File size
	l4 := widget.NewLabel("Target File Size (MB)")
	entryValidated := &filesize
	entryValidated.SetPlaceHolder("MB in number")
	entryValidated.SetText("10")

	// Run button
	runButton := widget.NewButton("Compress", func() {
		fmt.Println("Compress pressed")
		go compress()
	})

	home := container.New(layout.NewVBoxLayout(), lSelected, l1, sCodecs, l2, fpsSelection, l3, resSelection, l4, entryValidated, runButton)

	tabs := container.NewAppTabs(
		container.NewTabItemWithIcon("", theme.HomeIcon(), home),
		container.NewTabItemWithIcon("", theme.SettingsIcon(), widget.NewLabel("")),
	)
	tabs.SetTabLocation(container.TabLocationTop)

	// ----------Drag and drop screen----------

	vSelectionCon := container.NewCenter(
		widget.NewButton("Drag and drop video file or click to browse...", func() {
			fd := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
				if err != nil {
					dialog.ShowError(err, w)
					return
				}
				if reader == nil {
					fmt.Println("Cancelled")
					return
				}
				droppedFile = reader.URI()
				lSelected.SetText("Selected file: " + droppedFile.Path())
				w.SetContent(tabs)
			}, w)
			fd.Show()
		}),
	)

	w.SetOnDropped(func(pos fyne.Position, uris []fyne.URI) {
		if dropped {

		} else {
			dropped = true
			droppedFile = uris[0]
			lSelected.SetText("Selected file: " + droppedFile.Path())
			w.SetContent(tabs)
		}

	})

	w.SetContent(vSelectionCon)
	w.ShowAndRun()
}
