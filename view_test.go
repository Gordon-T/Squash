package main

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func viewInitTest() *view {
	v := &view{}
	_ = test.NewApp()
	v.w = test.NewWindow(nil)
	return v
}

func viewTestSetup() *view {
	m := modelInit()
	v := viewInitTest()
	p := presenterInit(v, m)

	p.m.detectOS()
	p.checkEnvironment()
	p.checkHwCodecs()

	v.makeUI(p)

	return v
}

func Test_setInputLabel(t *testing.T) {
	v := viewTestSetup()

	v.setInputLabel("Hello")

	if v.inputLabel.Text != "Hello" {
		t.Errorf("setInputLabel() = %s", v.inputLabel.Text)
	}
}
