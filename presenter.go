package main

import (
	"fyne.io/fyne/v2"
	"github.com/skratchdot/open-golang/open"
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
	p.m.selectInput()
	p.v.inputLabel.SetText("../" + p.m.inputFile.Name())
	p.v.outputLabel.SetText("../" + p.m.inputFile.Name())
}

func (p *presenter) onDroppedFile(f fyne.URI) {
	if p.m.encoding {
		return
	}
	p.m.setInputFile(f)
	p.m.setOutputFile(f)
	p.v.inputLabel.SetText("../" + p.m.inputFile.Name())
	p.v.outputLabel.SetText("../" + p.m.inputFile.Name())
}

func (p *presenter) onOutputClicked() {
	p.m.selectOutput()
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
