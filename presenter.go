package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"github.com/skratchdot/open-golang/open"
	d "github.com/sqweek/dialog"
)

type presenter struct {
	v view
	m model
}

func presenterInit(v *view, m *model) *presenter {
	p := &presenter{}
	p.m = *m
	p.v = *v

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
	if p.m.encoding {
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
	p.m.cancel()
	p.m.encoding = false
	p.clearProgress()
}

func (p *presenter) clearProgress() {
	p.m.resetProgress()
	p.v.resetProgress()
}

func (p *presenter) onRunClicked(s string) {
	p.clearProgress()
	// TODO: Should probably validate target size input and if no gpu hardware was selected for codec
	p.m.encoding = true
	p.m.updateFilesize(s)
	go p.m.compress()
	go p.handleProgressDialog(p.m.isEncoding)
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

func (p *presenter) onDownloadClicked() {
	p.m.setupHandBrake()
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
