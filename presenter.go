package main

import (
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
	selectInput()
	p.v.inputLabel.SetText("../" + droppedFile.Name())
	p.v.outputLabel.SetText("../" + droppedFile.Name())
}

func (p *presenter) onOutputClicked() {
	selectOutput()
	p.v.outputLabel.SetText("../" + outFile.Name())
}

func (p *presenter) onCancelClicked() {
	cancel()
}

func (p *presenter) onRunClicked() {
	p.m.encoding = true
	go compress()
	go p.v.handleProgressDialog()
}

func (p *presenter) onEncoderTypeRadioClicked(s string) {
	switch s {
	case "Software/CPU Based":
		p.m.hardwareType = 0
		p.v.setCodecStack(p.m.hardwareType)
	case "GPU Hardware Accelerated":
		p.m.hardwareType = 1
		p.v.setCodecStack(p.m.hardwareType)
	}

}

func (p *presenter) onSoftwareRadioClicked(s string) {
	switch s {
	case "x264/AVC":
		codec = 0
	case "x265/HEVC":
		codec = 1
	case "AV1":
		codec = 2
	}
}

func (p *presenter) onHardwareRadioClicked(s string) {
	switch s {
	case "NVENC x264":
		codec = 0
	case "NVENC x265":
		codec = 1
	}
}

func (p *presenter) onFpsClicked(s string) {
	switch s {
	case "Original":
		fps = 0
	case "30":
		fps = 1
	case "60":
		fps = 2
	}
}

func (p *presenter) onResolutionClicked(s string) {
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
}

func (p *presenter) onOpenFolderClicked() {
	open.Run(outFile.Path()[:len(outFile.Path())-len(outFile.Name())])
}
