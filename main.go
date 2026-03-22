package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/validation"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/Gordon-T/handbrake-go"
	d "github.com/sqweek/dialog"
)

var cancel context.CancelFunc
var encoding bool

var hardwareType int
var droppedFile fyne.URI
var outFile fyne.URI
var dropped bool = false
var codec int
var fps int
var resolution int
var filesize numEntry
var hardwareInfo map[string]bool //map[nvenc:true qsv:false vce:false vcn:false]

type numEntry struct {
	widget.Entry
}

func newNumEntry() *numEntry {
	e := &numEntry{}
	e.ExtendBaseWidget(e)
	e.Validator = validation.NewRegexp(`^\d+(\.\d+)?$`, "Must be a integer or decimal")
	return e
}

// Sets the selected video file
func selectInput() {
	filename, err := d.File().Filter("Video File", "mp4", "mkv", "webm", "avi", "mov", "wmv").Title("Select a File").Load()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Selected file:", filename)
	filePath := storage.NewFileURI(filename)
	reader, err := storage.Reader(filePath)
	if err != nil {
		// handle error
	}
	droppedFile = reader.URI()
}

func selectOutput() {
	filename, err := d.File().Title("Output File Location").Save()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Selected file:", filename)
	filePath := storage.NewFileURI(filename)
	reader, err := storage.Reader(filePath)
	if err != nil {
		// handle error
	}
	outFile = reader.URI()
	fmt.Println(outFile.Path())
}

func main() {
	// Ensure the temp file is deleted after execution
	// ----------Setup-------------
	hw, err := handbrake.HardwareCheck("HandBrakeCLI")
	if err != nil {
		fmt.Println(err)
	}
	hardwareInfo = hw

	os.Setenv("FYNE_THEME", "light")
	a := app.New()
	w := a.NewWindow("CompressCord")
	w.SetFixedSize(true)
	w.Resize(fyne.NewSize(445, 525))

	// ----------Main gui----------
	// TODO: Card based tabs to separate elements

	inputLabel := widget.NewLabel("") // TODO: Add ability to change files safely
	outputLabel := widget.NewLabel("")

	// Codec selection
	l1 := widget.NewRichTextFromMarkdown("**Video Encoder Hardware**")

	sCodecs := widget.NewRadioGroup([]string{"x264/AVC", "x265/HEVC", "AV1"}, func(s string) {
		switch s {
		case "x264/AVC":
			codec = 0
		case "x265/HEVC":
			codec = 1
		case "AV1":
			codec = 2
		}
		fmt.Println(codec)
	})
	sCodecs.Horizontal = true
	sCodecs.Required = true
	sCodecs.SetSelected("x264/AVC")

	hCodecs := widget.NewRadioGroup([]string{"NVENC x264", "NVENC x265"}, func(s string) {
		switch s {
		case "NVENC x264":
			codec = 3
		case "NVENC x265":
			codec = 4
		}
		fmt.Println(codec)
	})
	hCodecs.Horizontal = true
	hCodecs.Required = true
	hCodecs.SetSelected("NVENC x264")

	switchContainer := container.NewStack()
	hardwareRadio := widget.NewRadioGroup([]string{"Software/CPU Based", "GPU Hardware Accelerated"}, func(s string) {
		switch s { //TODO: Dynamically swap out select widget
		case "Software/CPU Based":
			hardwareType = 0
			switchContainer.Objects = []fyne.CanvasObject{sCodecs}
		case "GPU Hardware Accelerated":
			hardwareType = 1
			switchContainer.Objects = []fyne.CanvasObject{hCodecs}
		}
		switchContainer.Refresh()
	})
	hardwareRadio.Horizontal = true
	hardwareRadio.Required = true
	hardwareRadio.SetSelected("Software/CPU Based")

	// Framerate selection
	l2 := widget.NewRichTextFromMarkdown("**Framerate:**")
	fpsSelection := widget.NewSelect([]string{"Original", "30", "60"}, func(s string) {
		switch s {
		case "Original":
			fps = 0
		case "30":
			fps = 1
		case "60":
			fps = 2
		}
		fmt.Println(fps)
	})
	fpsSelection.SetSelectedIndex(0)
	//fpsSelection.Resize(fyne.NewSize(100, 35))

	// Resolution selection
	l3 := widget.NewRichTextFromMarkdown("**Resolution:**")
	resSelection := widget.NewSelect([]string{"Original", "480p", "720p", "1080p", "1440p", "2160p"}, func(s string) {
		switch s {
		case "Original":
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
	l4 := widget.NewRichTextFromMarkdown("**Target File Size (MB)**")
	entryValidated := newNumEntry()
	entryValidated.SetPlaceHolder("MB in number")
	entryValidated.SetText("10")

	// Run button
	runButton := widget.NewButton("Compress", func() {
		fmt.Println("Compress pressed")
		encoding = true
		lpasscount := widget.NewLabel("")
		pBar := widget.NewProgressBar()
		d := dialog.NewCustomWithoutButtons("Progress", container.NewVBox(
			lpasscount,
			pBar,
		), w)
		d.Show()
		d.Resize(fyne.NewSize(300, 125))
		go compress()
		go func() {
			ticker := time.NewTicker(200 * time.Millisecond)
			defer ticker.Stop()

			for range ticker.C {
				fyne.Do(func() {
					lpasscount.SetText("Pass " + strconv.Itoa(progressInfomation.pass) + "/" + strconv.Itoa(progressInfomation.totalPasses))
					pBar.SetValue(progressInfomation.percent)
				})

				if !encoding {
					fyne.Do(func() {
						d.Hide()
					})
					return
				}
			}
		}()
	})

	home := container.New(layout.NewVBoxLayout(),
		container.NewHBox(widget.NewButtonWithIcon("Selected File: ", theme.FolderIcon(), func() {
			selectInput()
			inputLabel.SetText("../" + droppedFile.Name())
			outputLabel.SetText("../" + droppedFile.Name())
		}), inputLabel),
		container.NewHBox(widget.NewButtonWithIcon("Output File: ", theme.FolderIcon(), func() { selectOutput(); outputLabel.SetText("../" + outFile.Name()) }), outputLabel),
		widget.NewSeparator(),
		container.NewCenter(l1),
		hardwareRadio,
		container.NewCenter(widget.NewRichTextFromMarkdown("**Video Codec**")),
		switchContainer,
		widget.NewSeparator(),
		container.NewHBox(l2, fpsSelection, l3, resSelection),
		container.NewCenter(l4),
		entryValidated,
		runButton,
	)

	tabs := container.NewAppTabs(
		container.NewTabItemWithIcon("", theme.HomeIcon(), home),
		container.NewTabItemWithIcon("", theme.SettingsIcon(), widget.NewLabel("")),
	)
	tabs.SetTabLocation(container.TabLocationTop)

	// ----------Drag and drop screen----------
	// TODO: Make it more pretty, probably rectangular cutdout type look for dropping with a func that opens file browser?
	vSelectionCon := container.NewCenter(
		widget.NewButtonWithIcon("Drag and drop video file or click to browse...", theme.FolderOpenIcon(), func() {
			selectInput()
			inputLabel.SetText("../" + droppedFile.Name())
			outputLabel.SetText("../" + droppedFile.Name())
			w.SetContent(tabs)
		}),
	)

	w.SetOnDropped(func(pos fyne.Position, uris []fyne.URI) {
		if encoding {
			return
		}
		dropped = true
		droppedFile = uris[0]
		inputLabel.SetText("../" + droppedFile.Name())
		outputLabel.SetText("../" + droppedFile.Name())
		w.SetContent(tabs)
	})

	w.SetContent(vSelectionCon)
	w.ShowAndRun()
}
