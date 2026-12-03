package main

import (
	"fmt"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/validation"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type view struct {
	errorMsg string

	inputLabel          *widget.Label
	outputLabel         *widget.Label
	inputButton         *widget.Button
	outputButton        *widget.Button
	encoderTypeRadio    *widget.RadioGroup
	codecStack          *fyne.Container
	softwareCodecRadio  *widget.RadioGroup
	hwStrings           []string
	hardwareCodecSelect *widget.Select
	fpsSelection        *widget.Select
	resolutionSelection *widget.Select
	filesizeEntry       *widget.Entry
	progressStatus      *widget.Label
	passCountLabel      *widget.Label
	etaCounterLabel     *widget.Label
	cancelButton        *widget.Button
	logCheck            *widget.Check
	notifcationCheck    *widget.Check
	progressDialog      *dialog.CustomDialog
	doneDialog          *dialog.CustomDialog
	setupDialog         *dialog.CustomDialog
	setupCompleteDialog *dialog.CustomDialog
	setupLocationLabel  *widget.RichText
	spinnerActivity     *widget.Activity
	runButton           *widget.Button
	progressBar         *widget.ProgressBar
	tabs                *container.AppTabs
	videoSettings       *fyne.Container
	setup               *fyne.Container
	dropScreen          *fyne.Container
	a                   fyne.App
	w                   fyne.Window
}

type fixedWidth struct {
	width float32
}

func (f *fixedWidth) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, i := range objects {
		i.Resize(fyne.NewSize(f.width, size.Height))
		i.Move(fyne.NewPos(0, 0))
	}
}

func (f *fixedWidth) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var h float32
	for _, i := range objects {
		i.Resize(fyne.NewSize(f.width, 1)) // force width constraint first
		h += i.MinSize().Height
	}
	return fyne.NewSize(f.width, h)
}

func (v *view) showErrorDialog(err error) {
	fyne.Do(func() {
		dialog.ShowError(err, v.w)
	})
}

func (v *view) setInputLabel(s string) {
	fyne.Do(func() {
		v.inputLabel.SetText(s)
	})
}

func (v *view) setOutputLabel(s string) {
	fyne.Do(func() {
		v.outputLabel.SetText(s)
	})
}

func (v *view) setProgressStatus(s string) {
	fyne.Do(func() {
		v.progressStatus.SetText(s)
	})
}

func (v *view) setPassCountLabel(s string) {
	fyne.Do(func() {
		v.passCountLabel.SetText(s)
	})
}

func (v *view) setETACounter(s string) {
	fyne.Do(func() {
		v.etaCounterLabel.SetText(s)
	})
}

func (v *view) setProgressBar(f float64) {
	fyne.Do(func() {
		v.progressBar.SetValue(f)
	})
}

func (v *view) setFilesizeEntry(s string) {
	fyne.Do(func() {
		v.filesizeEntry.SetText(s)
	})
}

func (v *view) setLogCheck(b bool) {
	fyne.Do(func() {
		v.logCheck.SetChecked(b)
	})
}

func (v *view) setNotificationCheck(b bool) {
	fyne.Do(func() {
		v.notifcationCheck.SetChecked(b)
	})
}

func (v *view) getFilesizeText() string {
	return v.filesizeEntry.Text
}

func (v *view) setFpsSelection(i int) {
	fyne.Do(func() {
		v.fpsSelection.SetSelectedIndex(i)
	})
}

func (v *view) setResolutionSelection(i int) {
	fyne.Do(func() {
		v.resolutionSelection.SetSelectedIndex(i)
	})
}

func (v *view) setCodecStack(i int) {
	fyne.Do(func() {
		switch i {
		case 0:
			v.codecStack.Objects = []fyne.CanvasObject{v.softwareCodecRadio}
		case 1:
			v.codecStack.Objects = []fyne.CanvasObject{v.hardwareCodecSelect}
		}
		v.codecStack.Refresh()
	})
}

func (v *view) setHardwareCodecSelect(s string) {
	fyne.Do(func() {
		v.hardwareCodecSelect.SetSelected(s)
	})
}

func (v *view) setEncoderTypeRadio(s string) {
	fyne.Do(func() {
		v.encoderTypeRadio.SetSelected(s)
	})
}

func (v *view) dismissProgressDialog() {
	fyne.Do(func() {
		v.progressDialog.Dismiss()
	})
}

func (v *view) dismissSetupDialog() {
	fyne.Do(func() {
		v.setupDialog.Dismiss()
	})
}

func (v *view) showSetupCompleteDialog() {
	fyne.Do(func() {
		v.setupCompleteDialog.Show()
	})
}

func (v *view) dismissSetupCompleteDialog() {
	fyne.Do(func() {
		v.setupCompleteDialog.Dismiss()
	})
}

func (v *view) showDoneDialog() {
	fyne.Do(func() {
		v.doneDialog.Show()
	})
}

func (v *view) dismissDoneDialog() {
	fyne.Do(func() {
		v.doneDialog.Dismiss()
	})
}

func (v *view) stopSpinner() {
	fyne.Do(func() {
		v.spinnerActivity.Stop()
		v.spinnerActivity.Hide()
	})
}

func (v *view) resetProgress() {
	fyne.Do(func() {
		v.progressStatus.SetText("Status: STARTING")
		v.passCountLabel.SetText("Pass: / ")
		v.etaCounterLabel.SetText("ETA: ")
		v.progressBar.SetValue(0)
	})
}

func (v *view) showSetup() {
	fyne.Do(func() {
		v.w.SetContent(v.setup)
	})
}

func (v *view) showDropScreen() {
	fyne.Do(func() {
		v.w.SetContent(v.tabs)
	})
}

func (v *view) setSoftwareCodecRadio(s string) {
	fyne.Do(func() {
		v.softwareCodecRadio.SetSelected(s)
	})
}

func (v *view) setHwCodecs(codecs []string) {
	v.hwStrings = codecs
	if v.hardwareCodecSelect != nil {
		fyne.Do(func() {
			v.hardwareCodecSelect.SetOptions(v.hwStrings)
			v.hardwareCodecSelect.SetSelectedIndex(0)
		})
	}

}

func (v *view) showNotification(title string, content string) {
	fyne.CurrentApp().SendNotification(&fyne.Notification{
		Title:   title,
		Content: content,
	})
}

func viewInit() *view {
	v := &view{}
	os.Setenv("FYNE_THEME", "light")
	v.a = app.New()
	fyne.Do(func() {
		{
			v.w = v.a.NewWindow("Squash")
			v.w.SetFixedSize(true)
			v.w.Resize(fyne.NewSize(465, 525))
		}
	})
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

	v.softwareCodecRadio = widget.NewRadioGroup([]string{"x264/AVC", "x265/HEVC", "VP9", "AV1"},
		func(s string) {
			p.onSoftwareRadioClicked(s)
		})
	v.softwareCodecRadio.Horizontal = true
	v.softwareCodecRadio.Required = true
	v.softwareCodecRadio.SetSelected("x264/AVC")

	v.hardwareCodecSelect = widget.NewSelect(v.hwStrings,
		func(s string) {
			p.onHardwareSelectClicked(s)
		})
	v.hardwareCodecSelect.SetSelected(v.hwStrings[0])

	v.codecStack = container.NewStack()
	v.codecStack.Objects = []fyne.CanvasObject{v.softwareCodecRadio}

	v.encoderTypeRadio = widget.NewRadioGroup([]string{"Software/CPU Based", "GPU Hardware Accelerated"},
		func(s string) {
			p.onEncoderTypeRadioClicked(s)
		})
	v.encoderTypeRadio.Horizontal = true
	v.encoderTypeRadio.Required = true
	v.encoderTypeRadio.SetSelected("Software/CPU Based")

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
	v.filesizeEntry.SetPlaceHolder(`Should be a integer or decimal. E.g. 10 or 10.0`)
	v.filesizeEntry.SetText("10")

	v.progressStatus = widget.NewLabel("Status: STARTING")
	v.passCountLabel = widget.NewLabel("Pass: / ")
	v.etaCounterLabel = widget.NewLabel("ETA: ")
	v.progressBar = widget.NewProgressBar()
	v.cancelButton = widget.NewButtonWithIcon("Cancel", theme.CancelIcon(),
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

	v.doneDialog = dialog.NewCustomWithoutButtons("Encode Complete",
		container.NewHBox(
			widget.NewButtonWithIcon("Open Folder", theme.FolderOpenIcon(), func() {
				p.onOpenFolderClicked()
			}),
			widget.NewButtonWithIcon("Close", theme.CancelIcon(), func() {
				p.onCancelClicked()
				v.doneDialog.Dismiss()
				v.showDropScreen()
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

	v.logCheck = widget.NewCheck("Write To Debug Log", func(b bool) {
		p.onLogCheckToggle(b)
	})

	v.notifcationCheck = widget.NewCheck("Encode Completion Notification", func(b bool) {
		p.onNotificationToggle(b)
	})
	v.notifcationCheck.SetChecked(true)

	saveButton := widget.NewButton("Save Settings",
		func() {
			p.onSaveClicked()
		})

	loadButton := widget.NewButton("Load Settings",
		func() {
			p.onLoadClicked()
		})

	dropReminder := canvas.NewText("Drag and drop is supported here too", theme.Color(theme.ColorNameForeground))
	dropReminder.TextSize = 10
	dropReminder.Alignment = fyne.TextAlignCenter
	v.videoSettings = container.New(layout.NewVBoxLayout(),
		//container.NewVBox(container.NewHBox(v.inputButton, v.inputLabel), container.NewHBox(v.outputButton, v.outputLabel)),
		//dropReminder,
		//widget.NewSeparator(),
		container.NewCenter(widget.NewRichTextFromMarkdown("**Video Encoder**")),
		v.encoderTypeRadio,
		container.NewCenter(widget.NewRichTextFromMarkdown("**Video Codec**")),
		v.codecStack,
		widget.NewSeparator(),
		container.NewHBox(fpsLabel, v.fpsSelection, resLabel, v.resolutionSelection),
		container.NewCenter(widget.NewRichTextFromMarkdown("**Target File Size (MB)**")),
		v.filesizeEntry,
		//v.runButton,
		widget.NewSeparator(),
		v.notifcationCheck,
		v.logCheck,
		saveButton,
		loadButton,
	)

	dropLabel := widget.NewLabel("Drag and drop your video file here to compress")
	dropLabel.Alignment = fyne.TextAlignCenter
	orLabel := widget.NewLabel("or")
	orLabel.Alignment = fyne.TextAlignCenter

	v.dropScreen = container.NewCenter(
		container.NewStack(
			container.NewVBox(
				widget.NewIcon(theme.DownloadIcon()),
				dropLabel,
				widget.NewSeparator(),
				orLabel,

				widget.NewButtonWithIcon("Click to browse...", theme.FolderOpenIcon(),
					func() {
						p.onInputClicked()
						v.progressDialog.Show()
						v.progressDialog.Resize(fyne.NewSize(300, 125))
						p.onRunClicked(v.filesizeEntry.Text)
					},
				),
			)),
	)

	v.spinnerActivity = widget.NewActivity()

	v.setupDialog = dialog.NewCustomWithoutButtons("Setting up HandBrakeCLI",
		container.NewVBox(
			v.spinnerActivity,
		),
		v.w,
	)

	exePath, err := os.Executable()
	if err != nil {
		// TODO: Figure out what behavior I want
		fmt.Println(err)
	}
	setupLocation := filepath.Dir(exePath)
	//TODO: determine os extension
	v.setupLocationLabel = widget.NewRichTextFromMarkdown("A portable copy of HandBrakeCLI was setup in the same folder as Squash:\n\n\n" + setupLocation + "\\HandBrakeCLI.exe")
	v.setupLocationLabel.Wrapping = fyne.TextWrapWord

	v.setupCompleteDialog = dialog.NewCustom("Setup Complete", "Ok",
		container.New(
			&fixedWidth{width: 400},
			v.setupLocationLabel),
		v.w,
	)

	var setupText = widget.NewLabel("Squash has detected that HandBrakeCLI is not installed either on your system environment or installed portably.\n\nHandBrakeCLI is another free and open source software that performs the video encoding and decoding and is required for Squash to function.\n\nPlease note that HandBrakeCLI is separate from having HandBrake installed.\n\nWould you like for Squash to download and setup a portable copy of HandBrakeCLI from Github automatically?\n\nIf not, you will have to manually obtain and install a copy of HandBrakeCLI.")
	setupText.Wrapping = fyne.TextWrapWord
	v.setup = container.NewVBox(
		container.NewCenter(widget.NewRichTextFromMarkdown("**Setup**")),
		setupText,
		widget.NewButtonWithIcon("Try auto setup", theme.DownloadIcon(),
			func() {
				v.spinnerActivity.Start()
				v.setupDialog.Show()
				p.onDownloadClicked()
			}),
		widget.NewButtonWithIcon("No (Close program)", theme.CancelIcon(),
			func() {
				os.Exit(0)
			}),
	)

	v.tabs = container.NewAppTabs(
		container.NewTabItemWithIcon("", theme.HomeIcon(), v.dropScreen),
		container.NewTabItemWithIcon("", theme.SettingsIcon(), v.videoSettings),
	)
	v.tabs.SetTabLocation(container.TabLocationTop)

	v.w.SetOnDropped(func(pos fyne.Position, uris []fyne.URI) {

		p.onDroppedFile(uris[0])

		// Compress on drop
		v.progressDialog.Show()
		v.progressDialog.Resize(fyne.NewSize(300, 125))
		p.onRunClicked(v.filesizeEntry.Text)

		//v.w.SetContent(v.tabs)
	})
}
