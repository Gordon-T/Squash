package main

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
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

func (p *presenter) onCloseClicked() {
	p.m.setState(idle)
}

func (p *presenter) loadSettings(onLoad bool) {
	// Set model states
	err := p.m.loadModel()
	if err != nil && onLoad {
		fmt.Println(err)
		return
	} else if err != nil {
		fmt.Println(err)
		p.v.showErrorDialog(err)
		return
	}

	// Set view states
	// Home tab
	// Prevent user from loading hw codec that isn't supported
	if p.m.getEncoderType() == 1 {
		hardwareStrings := p.m.checkHardware()
		var supported = slices.Contains(hardwareStrings, p.m.getHardwareEncoderType(p.m.getCodec()))
		if supported {
			p.v.setSoftwareCodecRadio("GPU Hardware Accelerated")
			p.v.setCodecStack(1)
			p.v.setHardwareCodecSelect(p.m.getHardwareEncoderType(p.m.getCodec()))
		} else {
			p.v.setCodecStack(0)
			p.v.setEncoderTypeRadio("Software/CPU Based")
			p.v.setSoftwareCodecRadio("x264/AVC")
		}
	} else { // sw codec
		p.v.setCodecStack(0)
		p.v.setEncoderTypeRadio("Software/CPU Based")
		p.v.setSoftwareCodecRadio(p.m.getSoftwareEncoderType(p.m.getCodec()))
	}

	p.v.setFpsSelection(p.m.getFps())
	p.v.setResolutionSelection(p.m.getResolution())

	strFilesize := strconv.FormatFloat(p.m.getFilesize(), 'f', -1, 64)
	p.v.updateFilesizeEntry(strFilesize)

	// General tab
	p.v.updateLogCheck(p.m.getLogging())
	p.m.updateNotificationCheck(p.m.getNotfication())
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

	p.v.updateInputLabel("../" + p.m.getInputName())
	p.v.updateOutputLabel("../" + p.m.getInputName())
}

func (p *presenter) onDroppedFile(f fyne.URI) {
	if p.m.getState() == encoding {
		return
	}

	var inputURI = URIConvert(f)
	var outputURI = URIConvert(f)

	p.m.setInputFile(inputURI)
	p.m.setOutputFile(outputURI)
	p.v.updateInputLabel("../" + p.m.getInputName())
	p.v.updateOutputLabel("../" + p.m.getInputName())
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
	p.v.updateOutputLabel("../" + p.m.getOutputName())
}

func (p *presenter) onCancelClicked() {
	p.m.setState(cancelled)
	cancelFunc := p.m.getCancel()
	cancelFunc()
	p.clearProgress()
	fyne.Do(func() {
		p.v.dismissProgressDialog()
	})
}

func (p *presenter) clearProgress() {
	p.m.resetProgress()
	p.v.resetProgress()
}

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
			p.v.updateProgressStatus("Status: " + state)
			p.v.updatePassCountLabel("Pass: " + passCount + "/" + totalPasses)
			p.v.updateETACounter("ETA: " + etaSeconds + " seconds")
			p.v.updateProgressBar(float64(progressPercent))
		})

		if checkFunc() == finished {
			fyne.Do(func() {
				p.v.dismissProgressDialog()
				p.v.showDoneDialog()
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

	if p.m.getCodecName() == "No Video Encoder Hardware Detected" {
		p.v.dismissProgressDialog()
		p.v.showErrorDialog(errors.New("No Video Encoder Hardware Detected!\n\nPlease choose a software based video encoder instead."))
		return
	}

	p.m.setState(scanning)
	err := p.m.updateFilesize(s)
	if err != nil {
		p.v.dismissProgressDialog()
		p.v.showErrorDialog(errors.New(`Specified target file size of "` + s + `"` + " is invalid.\nPlease type in a valid integer or decimal and try again."))
		return
	}

	ctx, cancelFunc := context.WithCancel(context.Background())
	p.m.setCancelFunc(cancelFunc)
	c := make(chan error)
	//go p.m.compress(ctx)
	go p.m.compress(ctx, c)
	go p.handleProgressDialog(p.m.getState)
	go func() {
		compressErr := <-c
		if compressErr != nil {
			fyne.Do(func() {
				p.v.dismissProgressDialog()
				p.v.showErrorDialog(compressErr)
				p.v.resetProgress()
			})
		}
		close(c)
	}()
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

func (p *presenter) checkEnvironment() error {

	_, err := exec.LookPath("HandBrakeCLI")
	if err != nil {
		// Check portable installation
		p.m.setHandBrakePath("./HandBrakeCLI")
		cmd := exec.Command("./HandBrakeCLI", "--version")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		err = cmd.Run()
		if err != nil {
			fmt.Println(err)
			p.m.detectOS()
			if p.m.getOS() == "linux" {
				// TODO: Show another prompt or something for directing to linux specific setup
			}
			p.m.setState(setup)
			//p.v.showSetup() // ERROR: Called before makeUI
			return errors.New("Show setup")
		}
	} else {
		fmt.Println("HandBrakeCLI detected")
		p.m.setHandBrakePath("HandBrakeCLI")
	}

	return nil
}

func (p *presenter) onDownloadClicked() {
	// Display progress dialog
	err := p.m.setupHandBrake()
	if err != nil {
		fyne.Do(func() {
			p.v.dismissSetupDialog()
			p.v.showErrorDialog(err) //TODO: Clean up setup files
		})
		p.m.setState(idle)
		return
	}
	p.m.checkHardware()
	if err != nil {
		fyne.Do(func() {
			p.v.dismissDoneDialog()
			p.v.showErrorDialog(err)
		})
		p.m.setState(idle)
		return
	}
	fyne.Do(func() {
		p.v.stopSpinner()
		p.v.dismissSetupDialog()
		p.v.showDropScreen()
	})

	//TODO: Clean up setup files
	p.m.setState(idle)
}

func (p *presenter) onLogCheckToggle(b bool) {
	p.m.updateLogCheck(b)
}

func (p *presenter) onNotificationToggle(b bool) {
	p.m.updateNotificationCheck(b)
}

func (p *presenter) onSaveClicked() {
	err := p.m.updateFilesize(p.v.getFilesizeText())
	if err != nil {
		fmt.Println(err)
		return
	}

	err = p.m.saveModel()
	if err != nil {
		p.v.showErrorDialog(err)
	}
}

func (p *presenter) onLoadClicked() {
	p.loadSettings(false)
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

// TODO: Clean this unreadable shit up and expose methods in model to return path and filename
func (p *presenter) onOpenFolderClicked() {
	open.Run(p.m.outputFile.Path()[:len(p.m.outputFile.Path())-len(p.m.outputFile.Name())])
}
