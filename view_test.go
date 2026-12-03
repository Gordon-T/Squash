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

	var have string = "input.mp4"
	var want string = "input.mp4"

	v.setInputLabel(have)

	if v.inputLabel.Text != want {
		t.Errorf("setInputLabel(%s) != %s", have, want)
	}
}

func Test_setOutputLabel(t *testing.T) {
	v := viewTestSetup()

	var have string = "output.mp4"
	var want string = "output.mp4"

	v.setOutputLabel(have)

	if v.outputLabel.Text != want {
		t.Errorf("setOutputLabel(%s) != %s", have, want)
	}
}

func Test_setProgressStatus(t *testing.T) {
	v := viewTestSetup()

	var have string = "ENCODING"
	var want string = "ENCODING"

	v.setProgressStatus(have)

	if v.progressStatus.Text != want {
		t.Errorf("setProgressStatus(%s) != %s", have, want)
	}
}

func Test_setPassCountLabel(t *testing.T) {
	v := viewTestSetup()

	var have string = "2"
	var want string = "2"

	v.setPassCountLabel(have)

	if v.passCountLabel.Text != want {
		t.Errorf("setPassCountLabel(%s) != %s", have, want)
	}
}

func Test_setETACounter(t *testing.T) {
	v := viewTestSetup()

	var have string = "22 seconds"
	var want string = "22 seconds"

	v.setETACounter(have)

	if v.etaCounterLabel.Text != want {
		t.Errorf("setETACounter(%s) != %s", have, want)
	}
}

func Test_setProgressBar(t *testing.T) {
	v := viewTestSetup()

	var have float64 = 0.991
	var want float64 = 0.991

	v.setProgressBar(have)

	if v.progressBar.Value != want {
		t.Errorf("setProgressBar(%f) != %f", have, want)
	}
}

func Test_setFilesizeEntry(t *testing.T) {
	v := viewTestSetup()

	var have string = "10"
	var want string = "10"

	v.setFilesizeEntry(have)

	if v.filesizeEntry.Text != want {
		t.Errorf("setFilesizeEntry(%s) != %s", have, want)
	}
}

func Test_view_setLogCheck(t *testing.T) {
	v := viewTestSetup()

	var have bool = true
	var want bool = true

	v.setLogCheck(have)

	if v.logCheck.Checked != want {
		t.Errorf("setFilesizeEntry(%t) != %t", have, want)
	}
}

func Test_view_setNotificationCheck(t *testing.T) {
	v := viewTestSetup()

	var have bool = true
	var want bool = true

	v.setNotificationCheck(have)

	if v.notifcationCheck.Checked != want {
		t.Errorf("setNotificationCheck(%t) != %t", have, want)
	}
}

func Test_getFilesizeText(t *testing.T) {
	v := viewTestSetup()

	var have string = "10"
	var want string = "10"

	v.filesizeEntry.SetText(have)

	if v.getFilesizeText() != want {
		t.Errorf("getFilesizeText(%s) != %s", have, want)
	}
}

func Test_setFpsSelection(t *testing.T) {
	v := viewTestSetup()

	var have int = 2
	var want string = "60"

	v.setFpsSelection(have)

	if v.fpsSelection.Selected != want {
		t.Errorf("setFpsSelection(%d) != %s", have, want)
	}
}

func Test_setResolutionSelection(t *testing.T) {
	v := viewTestSetup()

	var have int = 1
	var want string = "480p"

	v.setResolutionSelection(have)

	if v.resolutionSelection.Selected != want {
		t.Errorf("setResolutionSelection(%d) != %s", have, want)
	}
}

func Test_setCodecStack(t *testing.T) {
	v := viewTestSetup()

	var have int = 1
	var want_1 int = 1
	var want_2 = v.hardwareCodecSelect

	v.setCodecStack(have)

	if len(v.codecStack.Objects) != 1 {
		t.Errorf("codecStack has a length of %d, expected: %d", have, want_1)
	}

	if v.codecStack.Objects[0] != want_2 {
		t.Errorf("setCodecStack() did not set codecStack correctly, actual: %s", want_2.Selected)
	}

}

// Test depends on whatever HW you are running so this can be somewhat ignored
func Test_setHardwareCodecSelect(t *testing.T) {
	v := viewTestSetup()

	var have string = "AMD AV1"
	var want string = "AMD AV1"

	v.setHardwareCodecSelect(have)

	if v.hardwareCodecSelect.Selected != want {
		t.Errorf("setHardwareCodecSelect(%s) != %s, actual = %s", have, want, v.hardwareCodecSelect.Selected)
	}
}

func Test_setEncoderTypeRadio(t *testing.T) {
	v := viewTestSetup()

	var have string = "GPU Hardware Accelerated"
	var want string = "GPU Hardware Accelerated"

	v.setEncoderTypeRadio(have)

	if v.encoderTypeRadio.Selected != want {
		t.Errorf("setEncoderTypeRadio(%s) != %s", have, want)
	}
}

func Test_resetProgress(t *testing.T) {
	v := viewTestSetup()

	v.resetProgress()

	if v.progressStatus.Text != "Status: STARTING" {
		t.Errorf("resetProgress() did not reset progressStatus, actual = %s", v.progressStatus.Text)
	}
	if v.passCountLabel.Text != "Pass: / " {
		t.Errorf("resetProgress() did not reset passCountLabel, actual = %s", v.passCountLabel.Text)
	}
	if v.etaCounterLabel.Text != "ETA: " {
		t.Errorf("resetProgress() did not reset etaCounterLabel, actual = %s", v.etaCounterLabel.Text)
	}
	if v.progressBar.Value != 0 {
		t.Errorf("resetProgress() did not reset progressBar, actual = %f", v.progressBar.Value)
	}
}

func Test_setSoftwareCodecRadio(t *testing.T) {
	v := viewTestSetup()

	var have string = "AV1"
	var want string = "AV1"

	v.setSoftwareCodecRadio(have)

	if v.softwareCodecRadio.Selected != want {
		t.Errorf("setSoftwareCodecRadio(%s) != %s", have, want)
	}
}

func Test_setHwCodecs(t *testing.T) {
	v := viewTestSetup()

	var have []string
	var want_1 string = "codec_1"
	var want_2 string = "codec_2"
	have = append(have, "codec_1")
	have = append(have, "codec_2")

	v.setHwCodecs(have)

	if v.hwStrings[0] != want_1 {
		t.Errorf("hwStrings[0] != %s", want_1)

	}
	if v.hwStrings[1] != want_2 {
		t.Errorf("hwStrings[1] != %s", want_2)
	}

}
