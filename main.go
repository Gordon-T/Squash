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
	"github.com/skratchdot/open-golang/open"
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
var filesize *widget.Entry
var hardwareInfo map[string]bool //map[nvenc:true qsv:false vce:false vcn:false]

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
		fmt.Println(err)
	}
	droppedFile = reader.URI()
	outFile = reader.URI()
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
		fmt.Println(err)
	}
	outFile = reader.URI()
	fmt.Println(outFile.Path())
}

func main() {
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

	// Input and output selection
	var inputLabel = widget.NewLabel("")
	var outputLabel = widget.NewLabel("")
	var inputBtn = container.NewHBox(widget.NewButtonWithIcon("Selected File: ", theme.FolderIcon(),
		func() {
			selectInput()
			inputLabel.SetText("../" + droppedFile.Name())
			outputLabel.SetText("../" + droppedFile.Name())
		}),
		inputLabel,
	)

	var outputBtn = container.NewHBox(widget.NewButtonWithIcon("Output File: ", theme.FolderIcon(), func() { selectOutput(); outputLabel.SetText("../" + outFile.Name()) }), outputLabel)

	// Codec selection
	var hwLabel = widget.NewRichTextFromMarkdown("**Video Encoder Hardware**")

	var sCodecs = widget.NewRadioGroup([]string{"x264/AVC", "x265/HEVC", "AV1"}, func(s string) {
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

	var hCodecs = widget.NewRadioGroup([]string{"NVENC x264", "NVENC x265"}, func(s string) {
		switch s {
		case "NVENC x264":
			codec = 0
		case "NVENC x265":
			codec = 1
		}
		fmt.Println(codec)
	})
	hCodecs.Horizontal = true
	hCodecs.Required = true
	hCodecs.SetSelected("NVENC x264")

	var codecSelection = container.NewStack()
	var hardwareRadio = widget.NewRadioGroup([]string{"Software/CPU Based", "GPU Hardware Accelerated"}, func(s string) {
		switch s {
		case "Software/CPU Based":
			hardwareType = 0
			codecSelection.Objects = []fyne.CanvasObject{sCodecs}
		case "GPU Hardware Accelerated":
			hardwareType = 1
			codecSelection.Objects = []fyne.CanvasObject{hCodecs}
		}
		codecSelection.Refresh()
	})
	hardwareRadio.Horizontal = true
	hardwareRadio.Required = true
	hardwareRadio.SetSelected("Software/CPU Based")

	// Framerate selection
	var fpsLabel = widget.NewRichTextFromMarkdown("**Framerate:**")
	var fpsSelection = widget.NewSelect([]string{"Original", "30", "60"}, func(s string) {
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

	// Resolution selection
	var resLabel = widget.NewRichTextFromMarkdown("**Resolution:**")
	var resSelection = widget.NewSelect([]string{"Original", "480p", "720p", "1080p", "1440p", "2160p"}, func(s string) {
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
	var filesizeLabel = widget.NewRichTextFromMarkdown("**Target File Size (MB)**")
	filesize = widget.NewEntry()
	filesize.ExtendBaseWidget(filesize)
	filesize.Validator = validation.NewRegexp(`^\d+(\.\d+)?$`, "Must be a integer or decimal")
	filesize.SetPlaceHolder("MB in number")
	filesize.SetText("10")

	// Progress dialogs
	var passCountLabel = widget.NewLabel("")
	var progressBar = widget.NewProgressBar()
	var cancelBtn = widget.NewButton("Cancel", func() {
		cancel()
	})
	var progressDialog = dialog.NewCustomWithoutButtons("Progress", container.NewVBox( // TODO: Clean up progress after completion or cancellation
		passCountLabel,
		progressBar,
		cancelBtn,
	), w)

	var doneDialog = dialog.NewCustom("Encode Complete", "Close",
		container.NewVBox(
			widget.NewLabel(""),
			widget.NewButton("Open Folder", func() {
				open.Run(outFile.Path()[:len(outFile.Path())-len(outFile.Name())])
			}),
		),
		w,
	)

	// Run button
	var runButton = widget.NewButton("Compress", func() {
		fmt.Println("Compress pressed")
		encoding = true

		progressDialog.Show()
		progressDialog.Resize(fyne.NewSize(300, 125))

		go compress()
		go func() {
			ticker := time.NewTicker(200 * time.Millisecond)
			defer ticker.Stop()

			for range ticker.C {
				p := readProgress()
				fyne.Do(func() {
					passCountLabel.SetText("Status: " + p.State + "\nPass " + strconv.Itoa(p.Working.Pass) + "/" + strconv.Itoa(p.Working.PassCount) + "\n" + "ETA: " + strconv.Itoa(p.Working.ETASeconds) + " seconds")
					progressBar.SetValue(float64(p.Working.Progress))
				})

				if !encoding {
					fyne.Do(func() {
						progressDialog.Hide()
						doneDialog.Show()
						fyne.CurrentApp().SendNotification(&fyne.Notification{
							Title:   "CompressCord",
							Content: "Encode done!",
						})
					})
					return
				}
			}
		}()
	})

	// ----------Layout order----------
	var home = container.New(layout.NewVBoxLayout(),
		inputBtn,
		outputBtn,
		widget.NewSeparator(),
		container.NewCenter(hwLabel),
		hardwareRadio,
		container.NewCenter(widget.NewRichTextFromMarkdown("**Video Codec**")),
		codecSelection,
		widget.NewSeparator(),
		container.NewHBox(fpsLabel, fpsSelection, resLabel, resSelection),
		container.NewCenter(filesizeLabel),
		filesize,
		runButton,
	)

	var tabs = container.NewAppTabs(
		container.NewTabItemWithIcon("", theme.HomeIcon(), home),
		container.NewTabItemWithIcon("", theme.SettingsIcon(), widget.NewLabel("")),
	)
	tabs.SetTabLocation(container.TabLocationTop)

	// ----------Drag and drop screen----------
	// TODO: Make it more pretty, probably rectangular cutdout type look for dropping with a func that opens file browser?
	var vSelectionCon = container.NewCenter(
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
