package main

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"syscall"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"github.com/skratchdot/open-golang/open"
	d "github.com/sqweek/dialog"
)

type presenter struct {
	v *view
	m *model
}

func presenterInit(v *view, m *model) *presenter {
	p := &presenter{}
	p.m = m
	p.v = v

	return p
}

func (p *presenter) setInputLabel(s string) {
	p.v.updateInputLabel(s)
}

func (p *presenter) setOutputLabel(s string) {
	p.v.updateInputLabel(s)
}

func (p *presenter) setPassCountLabel(s string) {
	p.v.updateInputLabel(s)
}

func (p *presenter) onInputClicked() {
	filename, err := d.File().Filter("Video File", "mp4", "m4v", "mkv", "webm", "avi", "mov", "wmv", "flv").Title("Select a File").Load()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Selected file:", filename)
	filePath := storage.NewFileURI(filename)
	reader, err := storage.Reader(filePath)
	if err != nil {
		fmt.Println(err)
	}
	p.m.setInputFile(URIConvert(reader.URI()))
	p.m.setOutputFile(URIConvert(reader.URI()))

	p.v.inputLabel.SetText("../" + p.m.inputFile.Name())
	p.v.outputLabel.SetText("../" + p.m.inputFile.Name())
}

func URIConvert(f fyne.URI) *fileURI {
	var newURI = new(fileURI)
	newURI.filePath = f.Path()
	newURI.fileName = f.Name()
	newURI.fileExtension = f.Extension()

	return newURI
}

func (p *presenter) onDroppedFile(f fyne.URI) {
	if p.m.getState() == encoding {
		return
	}

	var inputURI = URIConvert(f)
	var outputURI = URIConvert(f)

	p.m.setInputFile(inputURI)
	p.m.setOutputFile(outputURI)
	p.v.inputLabel.SetText("../" + p.m.inputFile.Name())
	p.v.outputLabel.SetText("../" + p.m.inputFile.Name())
}

func (p *presenter) onOutputClicked() {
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
	p.m.setOutputFile(URIConvert(reader.URI()))
	p.v.outputLabel.SetText("../" + p.m.outputFile.Name())
}

func (p *presenter) onCancelClicked() {
	p.m.setState(cancelled)
	cancelFunc := p.m.getCancel()
	cancelFunc()
	p.clearProgress()
	fyne.Do(func() {
		p.v.progressDialog.Dismiss()
	})
}

func (p *presenter) clearProgress() {
	p.m.resetProgress()
	p.v.resetProgress()
}

// TODO: Move widget updates back to view
func (p *presenter) handleProgressDialog(checkFunc func() programState) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		if checkFunc() == cancelled {
			return
		}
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
		fyne.Do(func() {
			p.v.progressStatus.SetText("Status: " + state)
			p.v.passCountLabel.SetText("Pass: " + passCount + "/" + totalPasses)
			p.v.etaCounterLabel.SetText("ETA: " + etaSeconds + " seconds")
			p.v.progressBar.SetValue(float64(progressPercent))
		})

		if checkFunc() == finished {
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

func (p *presenter) onRunClicked(s string) {
	p.clearProgress()
	// TODO: Should probably validate target size input

	if p.m.getCodec() == "No Video Encoder Hardware Detected" {
		p.v.progressDialog.Dismiss() // TODO: probably should expose a func in the view for this
		p.v.showErrorDialog(errors.New("No Video Encoder Hardware Detected!\n\nPlease choose a software based video encoder instead."))
		return
	}

	p.m.setState(scanning)
	err := p.m.updateFilesize(s)
	if err != nil {
		p.v.progressDialog.Dismiss() // TODO: probably should expose a func in the view for this
		p.v.showErrorDialog(errors.New(`Specified target file size of "` + s + `"` + " is invalid.\nPlease type in a valid integer or decimal and try again."))
		return
	}
	var ctx context.Context
	ctx, p.m.cancel = context.WithCancel(context.Background())
	go p.m.compress(ctx)
	go p.handleProgressDialog(p.m.getState)
}

func (p *presenter) onEncoderTypeRadioClicked(s string) {
	switch s {
	case "Software/CPU Based":
		p.m.updateEncoderType(0)
		p.v.setCodecStack(p.m.hardwareType)
	case "GPU Hardware Accelerated":
		p.m.updateEncoderType(1)
		p.v.setCodecStack(p.m.hardwareType)
	}

}

func (p *presenter) checkHwCodecs() {
	codecs := p.m.checkHardware()
	p.v.setHwCodecs(codecs)
}

func (p *presenter) checkEnvironment() {

	_, err := exec.LookPath("HandBrakeCLI")
	if err != nil {
		// Check portable installation
		p.m.hbPath = "./HandBrakeCLI"
		cmd := exec.Command("./HandBrakeCLI", "--version")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		err = cmd.Run()
		if err != nil {
			fmt.Println(err)
			p.m.detectOS()
			if p.m.systemOS == "linux" {
				// TODO: Show another prompt or something for directing to linux specific setup
			}
			p.m.setState(setup)
			p.v.showSetup()
		}
	} else {
		fmt.Println("HandBrakeCLI detected")
		p.m.hbPath = "HandBrakeCLI"
	}
}

func (p *presenter) onDownloadClicked() {
	// Display progress dialog
	p.m.setupHandBrake()
	p.m.checkHardware()
	fyne.Do(func() {
		p.v.spinnerActivity.Stop()
		p.v.setupDialog.Dismiss()
		p.v.w.SetContent(p.v.dropScreen)
	})
	p.m.setState(idle)
}

func (p *presenter) readProgress() *hbProgress {
	return p.m.readProgress()
}

func (p *presenter) onSoftwareRadioClicked(s string) {
	p.m.updateSoftwareEncoderType(s)
}

func (p *presenter) onHardwareSelectClicked(s string) {
	p.m.updateHardwareEncoderType(s)
}

func (p *presenter) onFpsClicked(s string) {
	p.m.updateFps(s)
}

func (p *presenter) onResolutionClicked(s string) {
	p.m.updateResolution(s)
}

func (p *presenter) onOpenFolderClicked() {
	open.Run(p.m.outputFile.Path()[:len(p.m.outputFile.Path())-len(p.m.outputFile.Name())])
}
