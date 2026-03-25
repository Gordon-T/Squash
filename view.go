package main

import (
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
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type view struct {
	inputLabel          *widget.Label
	outputLabel         *widget.Label
	inputButton         *widget.Button
	outputButton        *widget.Button
	encoderTypeRadio    *widget.RadioGroup
	codecStack          *fyne.Container
	softwareCodecRadio  *widget.RadioGroup
	hardwareCodecRadio  *widget.RadioGroup
	fpsSelection        *widget.Select
	resolutionSelection *widget.Select
	filesizeEntry       *widget.Entry
	progressStatus      *widget.Label
	passCountLabel      *widget.Label
	etaCounterLabel     *widget.Label
	cancelButton        *widget.Button
	progressDialog      *dialog.CustomDialog
	doneDialog          *dialog.CustomDialog
	runButton           *widget.Button
	progressBar         *widget.ProgressBar
	tabs                *container.AppTabs
	home                *fyne.Container
	dropScreen          *fyne.Container
	a                   fyne.App
	w                   fyne.Window
}

func (v *view) updateInputLabel(s string) {
	v.inputLabel.SetText(s)
}

func (v *view) updateOutputLabel(s string) {
	v.outputLabel.SetText(s)
}

func (v *view) updatePassCountLabel(s string) {
	v.passCountLabel.SetText(s)
}

func (p *presenter) handleProgressDialog(checkFunc func() bool) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		var progressData = p.readProgress()
		var state = "STARTING"
		var passCount = ""
		var totalPasses = ""
		var etaSeconds = "Calculating"
		var progressPercent float64
		if progressData != nil {
			state = progressData.State
			if state == "" {
				state = "STARTING"
			}
			passCount = strconv.Itoa(progressData.Working.Pass)
			totalPasses = strconv.Itoa(progressData.Working.PassCount)
			etaSeconds = strconv.Itoa(progressData.Working.ETASeconds)
			if etaSeconds == "0" && (state == "STARTING" || state == "SCANNING" || state == "WORKING") {
				etaSeconds = "Calculating"
			}
			progressPercent = float64(progressData.Working.Progress)
		}
		fyne.Do(func() { // TODO: separate each line and clean up after done
			p.v.progressStatus.SetText("Status: " + state)
			p.v.passCountLabel.SetText("Pass: " + passCount + "/" + totalPasses)
			p.v.etaCounterLabel.SetText("ETA: " + etaSeconds + " seconds")
			p.v.progressBar.SetValue(float64(progressPercent))
		})

		if !checkFunc() {
			fyne.Do(func() {
				p.v.progressDialog.Hide()
				p.v.doneDialog.Show()
				fyne.CurrentApp().SendNotification(&fyne.Notification{
					Title:   "CompressCord",
					Content: "Encode done!",
				})
				p.clearProgress()
			})
			return
		}
	}
}

func (v *view) setCodecStack(i int) {
	switch i {
	case 0:
		v.codecStack.Objects = []fyne.CanvasObject{v.softwareCodecRadio}
	case 1:
		v.codecStack.Objects = []fyne.CanvasObject{v.hardwareCodecRadio}
	}
	v.codecStack.Refresh()
}

func (v *view) resetProgress() {
	v.progressStatus.SetText("Status: STARTING")
	v.passCountLabel.SetText("Pass: / ")
	v.etaCounterLabel.SetText("ETA: ")
	v.progressBar.SetValue(0)
}

func viewInit() *view {
	v := &view{}
	os.Setenv("FYNE_THEME", "light")
	v.a = app.New()
	v.w = v.a.NewWindow("CompressCord")
	v.w.SetFixedSize(true)
	v.w.Resize(fyne.NewSize(445, 525))
	return v
}

func (v *view) makeUI(p *presenter) {

	v.inputLabel = widget.NewLabel("")

	v.outputLabel = widget.NewLabel("")

	v.inputButton = widget.NewButtonWithIcon("Selected File: ", theme.FolderIcon(),
		func() {
			p.onInputClicked()
		})

	v.outputButton = widget.NewButtonWithIcon("Output File: ", theme.FolderIcon(),
		func() {
			p.onOutputClicked()
		})

	v.encoderTypeRadio = widget.NewRadioGroup([]string{"Software/CPU Based", "GPU Hardware Accelerated"},
		func(s string) {
			p.onEncoderTypeRadioClicked(s)
		})
	v.encoderTypeRadio.Horizontal = true
	v.encoderTypeRadio.Required = true
	v.encoderTypeRadio.Selected = "Software/CPU Based"

	v.softwareCodecRadio = widget.NewRadioGroup([]string{"x264/AVC", "x265/HEVC", "AV1"},
		func(s string) {
			p.onSoftwareRadioClicked(s)
		})
	v.softwareCodecRadio.Horizontal = true
	v.softwareCodecRadio.Required = true
	v.softwareCodecRadio.Selected = "x264/AVC"

	v.hardwareCodecRadio = widget.NewRadioGroup([]string{"NVENC x264", "NVENC x265"},
		func(s string) {
			p.onHardwareRadioClicked(s)
		})
	v.hardwareCodecRadio.Horizontal = true
	v.hardwareCodecRadio.Required = true
	v.hardwareCodecRadio.Selected = "NVENC x264"

	v.codecStack = container.NewStack()
	v.codecStack.Objects = []fyne.CanvasObject{v.softwareCodecRadio}

	v.fpsSelection = widget.NewSelect([]string{"Original", "30", "60"},
		func(s string) {
			p.onFpsClicked(s)
		})
	v.fpsSelection.SetSelectedIndex(0)

	v.resolutionSelection = widget.NewSelect([]string{"Original", "480p", "720p", "1080p", "1440p", "2160p"},
		func(s string) {
			p.onResolutionClicked(s)
		})
	v.resolutionSelection.SetSelectedIndex(0)

	v.filesizeEntry = widget.NewEntry()
	v.filesizeEntry.ExtendBaseWidget(v.filesizeEntry)
	v.filesizeEntry.Validator = validation.NewRegexp(`^\d+(\.\d+)?$`, "Must be a integer or decimal")
	v.filesizeEntry.SetPlaceHolder("MB in number")
	v.filesizeEntry.SetText("10")

	v.progressStatus = widget.NewLabel("Status: STARTING")
	v.passCountLabel = widget.NewLabel("Pass: / ")
	v.etaCounterLabel = widget.NewLabel("ETA: ")
	v.progressBar = widget.NewProgressBar()
	v.cancelButton = widget.NewButton("Cancel",
		func() {
			p.onCancelClicked()
		})

	v.progressDialog = dialog.NewCustomWithoutButtons("Progress", container.NewVBox(
		v.progressStatus,
		v.passCountLabel,
		v.etaCounterLabel,
		v.progressBar,
		v.cancelButton,
	), v.w)

	v.doneDialog = dialog.NewCustom("Encode Complete", "Close",
		container.NewVBox(
			widget.NewLabel(""),
			widget.NewButton("Open Folder", func() {
				p.onOpenFolderClicked()
			}),
		), v.w)

	v.runButton = widget.NewButton("Compress",
		func() {
			v.progressDialog.Show()
			v.progressDialog.Resize(fyne.NewSize(300, 125))
			p.onRunClicked(v.filesizeEntry.Text)
		})

	var fpsLabel = widget.NewRichTextFromMarkdown("**Framerate:**")
	var resLabel = widget.NewRichTextFromMarkdown("**Resolution:**")

	v.home = container.New(layout.NewVBoxLayout(),
		container.NewVBox(container.NewHBox(v.inputButton, v.inputLabel), container.NewHBox(v.outputButton, v.outputLabel)),
		widget.NewSeparator(),
		container.NewCenter(widget.NewRichTextFromMarkdown("**Video Encoder Hardware**")),
		v.encoderTypeRadio,
		container.NewCenter(widget.NewRichTextFromMarkdown("**Video Codec**")),
		v.codecStack,
		widget.NewSeparator(),
		container.NewHBox(fpsLabel, v.fpsSelection, resLabel, v.resolutionSelection),
		container.NewCenter(widget.NewRichTextFromMarkdown("**Target File Size (MB)**")),
		v.filesizeEntry,
		v.runButton,
	)

	v.dropScreen = container.NewCenter(
		widget.NewButtonWithIcon("Drag and drop video file or click to browse...", theme.FolderOpenIcon(), func() {
			p.onInputClicked()
			v.w.SetContent(v.tabs)
		}),
	)

	v.tabs = container.NewAppTabs(
		container.NewTabItemWithIcon("", theme.HomeIcon(), v.home),
		container.NewTabItemWithIcon("", theme.SettingsIcon(), widget.NewLabel("")),
	)
	v.tabs.SetTabLocation(container.TabLocationTop)

	// TODO: this shit
	/* 	v.w.SetOnDropped(func(pos fyne.Position, uris []fyne.URI) {
		if encoding {
			return
		}
		inputFile = uris[0]

		inputLabel.SetText("../" + inputFile.Name())
		outputLabel.SetText("../" + inputFile.Name())
		w.SetContent(tabs)
	}) */
}

func main() {
	var model = modelInit()
	var view = viewInit()

	var presenter = presenterInit(view, model)
	presenter.v.makeUI(presenter)
	fmt.Println("here")
	presenter.v.w.SetContent(presenter.v.dropScreen)
	presenter.v.w.ShowAndRun()
}

/* func main() {
	// ----------Setup-------------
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
			inputLabel.SetText("../" + inputFile.Name())
			outputLabel.SetText("../" + inputFile.Name())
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

	var hCodecs = widget.NewRadioGroup([]string{"NVENC x264", "NVENC x265"}, func(s string) { // TODO: Use hardware check and dynamically populate this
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
			inputLabel.SetText("../" + inputFile.Name())
			outputLabel.SetText("../" + inputFile.Name())
			w.SetContent(tabs)
		}),
	)

	w.SetOnDropped(func(pos fyne.Position, uris []fyne.URI) {
		if encoding {
			return
		}
		dropped = true
		inputFile = uris[0]

		inputLabel.SetText("../" + inputFile.Name())
		outputLabel.SetText("../" + inputFile.Name())
		w.SetContent(tabs)
	})

	w.SetContent(vSelectionCon)
	w.ShowAndRun()
}
*/
