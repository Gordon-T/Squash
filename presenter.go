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

// TODO: Check why this isn't used
func (p *presenter) setInputLabel(s string) {
	p.v.setInputLabel(s)
}

func (p *presenter) setOutputLabel(s string) {
	p.v.setOutputLabel(s)
}

func (p *presenter) setPassCountLabel(s string) {
	p.v.setPassCountLabel(s)
}

func (p *presenter) onCloseClicked() {
	p.m.setState(idle)
}

func (p *presenter) loadSettings(onLoad bool) {
	// Should check if values in the settings are actually valid?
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
		var supported = slices.Contains(hardwareStrings, p.m.getHardwareEncoderType(p.m.getHardwareCodec()))
		if supported {
			p.v.setCodecStack(1)
			p.v.setEncoderTypeRadio("GPU Hardware Accelerated")
			p.v.setHardwareCodecSelect(p.m.getHardwareEncoderType(p.m.getHardwareCodec()))
			p.v.setSoftwareCodecRadio(p.m.getSoftwareEncoderType(p.m.getSoftwareCodec()))
		} else {
			p.v.setCodecStack(0)
			p.v.setEncoderTypeRadio("Software/CPU Based")
			p.v.setSoftwareCodecRadio(p.m.getSoftwareEncoderType(p.m.getSoftwareCodec()))
		}
	} else { // sw codec
		p.v.setCodecStack(0)
		p.v.setEncoderTypeRadio("Software/CPU Based")
		p.v.setSoftwareCodecRadio(p.m.getSoftwareEncoderType(p.m.getSoftwareCodec()))
	}

	p.v.setFpsSelection(p.m.getFps())
	p.v.setResolutionSelection(p.m.getResolution())

	strFilesize := strconv.FormatFloat(p.m.getFilesize(), 'f', -1, 64)
	p.v.setFilesizeEntry(strFilesize)

	// General tab
	p.v.setLogCheck(p.m.getLogging())
	p.v.setNotificationCheck(p.m.getNotfication())
}

func (p *presenter) onInputClicked() {
	filename, err := d.File().Filter("Video File", "mp4", "m4v", "mkv", "webm", "avi", "mov", "wmv", "flv").Title("Select a Video").Load()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Selected file:", filename)
	filePath := storage.NewFileURI(filename)
	reader, err := storage.Reader(filePath)
	if err != nil {
		fmt.Println(err)
	}

	outputURI := URIConvert(reader.URI()).addFileSuffix("_squashed")

	p.m.setInputFile(URIConvert(reader.URI()))
	p.m.setOutputFile(outputURI)

	p.setInputLabel("../" + p.m.getInputName())
	p.setOutputLabel("../" + p.m.getOutputName())
}

func (p *presenter) onDroppedFile(f fyne.URI) {
	if p.m.getState() == encoding || p.m.getState() == scanning {
		return
	}

	var inputURI = URIConvert(f)

	outputURI := URIConvert(f).addFileSuffix("_squashed")

	p.m.setInputFile(inputURI)
	p.m.setOutputFile(outputURI)
	p.setInputLabel("../" + p.m.getInputName())
	p.setOutputLabel("../" + p.m.getOutputName())
}

func (p *presenter) onOutputClicked() {
	filename, err := d.File().Filter("Video File", "mp4", "mkv", "webm").Title("Output File Location").Save()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Selected file:", filename)
	filePath := storage.NewFileURI(filename)
	reader, err := storage.Reader(filePath)
	if err != nil {
		fmt.Println(err)
	}

	outputURI := URIConvert(reader.URI()).addFileSuffix("_squashed")

	p.m.setOutputFile(outputURI)
	p.setOutputLabel("../" + p.m.getOutputName())
}

func (p *presenter) onCancelClicked() {
	p.m.setState(cancelled)
	cancelFunc := p.m.getCancel()
	cancelFunc()
	p.clearProgress()
	p.v.dismissProgressDialog()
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
		p.v.setProgressStatus("Status: " + state)
		p.v.setPassCountLabel("Pass: " + passCount + "/" + totalPasses)
		p.v.setETACounter("ETA: " + etaSeconds + " seconds")
		p.v.setProgressBar(float64(progressPercent))
		if checkFunc() == finished {
			p.v.dismissProgressDialog()
			p.v.showDoneDialog()
			if p.m.getNotfication() {
				p.v.showNotification("Squash", "Encode Complete")
			}
			p.clearProgress()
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
	err := p.m.setFilesize(s)
	if err != nil {
		p.v.dismissProgressDialog()
		p.v.showErrorDialog(errors.New(`Specified target file size of "` + s + `"` + " is invalid.\nPlease type in a valid integer or decimal and try again."))
		return
	}

	ctx, cancelFunc := context.WithCancel(context.Background())
	p.m.setCancelFunc(cancelFunc)
	c := make(chan error)
	go p.m.compress(ctx, c)
	go p.handleProgressDialog(p.m.getState)
	go func() {
		compressErr := <-c
		if compressErr != nil {
			p.v.dismissProgressDialog()
			p.v.showErrorDialog(compressErr)
			p.v.resetProgress()
		}
		close(c)
	}()
}

func (p *presenter) onEncoderTypeRadioClicked(s string) {
	switch s {
	case "Software/CPU Based":
		p.m.setEncoderType(0)
		p.v.setCodecStack(p.m.getEncoderType())
	case "GPU Hardware Accelerated":
		p.m.setEncoderType(1)
		p.v.setCodecStack(p.m.getEncoderType())
	}
}

func (p *presenter) checkHwCodecs() {
	codecs := p.m.checkHardware()
	p.v.setHwCodecs(codecs)
}

func (p *presenter) checkEnvironment() error {
	// TODO: flatpak run --command=HandBrakeCLI fr.handbrake.ghb <options...>
	if p.m.getOS() == "linux" {
		p.m.setHandBrakePath("flatpak run --command=HandBrakeCLI fr.handbrake.ghb")
		cmd := exec.Command("flatpak run --command=HandBrakeCLI fr.handbrake.ghb", "--version")
		err := cmd.Run()
		if err != nil {
			fmt.Println(err)
			p.m.setState(setup)
			return errors.New("Show setup")
		}
	} else if p.m.getOS() == "windows" {
		_, err := exec.LookPath("HandBrakeCLI")
		if err != nil {
			// Check portable installation
			p.m.setHandBrakePath("./HandBrakeCLI")
			cmd := exec.Command("./HandBrakeCLI", "--version")
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
			err = cmd.Run()
			if err != nil {
				fmt.Println(err)
				p.m.setState(setup)
				return errors.New("Show setup")
			}
		} else {
			fmt.Println("HandBrakeCLI detected")
			p.m.setHandBrakePath("HandBrakeCLI")
		}
	}

	return nil
}

func (p *presenter) onDownloadClicked() {
	go func() {
		// Display progress dialog
		err := p.m.setupHandBrake()
		if err != nil {
			p.v.dismissSetupDialog()
			p.v.showErrorDialog(err)
			cleanupSetup()
			p.m.setState(idle)
			return
		}
		p.checkHwCodecs()
		p.loadSettings(false)
		p.v.stopSpinner()
		p.v.dismissSetupDialog()
		p.v.showDropScreen()

		cleanupSetup()
		p.v.showSetupCompleteDialog()

		p.m.setState(idle)
	}()

}

func (p *presenter) onLogCheckToggle(b bool) {
	p.m.setLogCheck(b)
}

func (p *presenter) onNotificationToggle(b bool) {
	p.m.setNotificationCheck(b)
}

func (p *presenter) onSaveClicked() {
	err := p.m.setFilesize(p.v.getFilesizeText())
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
	p.m.setSoftwareEncoderType(s)
}

func (p *presenter) onHardwareSelectClicked(s string) {
	p.m.setHardwareEncoderType(s)
}

func (p *presenter) onFpsClicked(s string) {
	p.m.setFps(s)
}

func (p *presenter) onResolutionClicked(s string) {
	p.m.setResolution(s)
}

func (p *presenter) onOpenFolderClicked() {
	open.Run(p.m.outputFile.Path()[:len(p.m.outputFile.Path())-len(p.m.outputFile.Name())])
}
