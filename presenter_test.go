package main

import (
	"testing"
)

func presenterTestSetup() *presenter {
	m := modelInit()
	v := viewInitTest()
	p := presenterInit(v, m)

	p.m.detectOS()
	p.checkEnvironment()
	p.checkHwCodecs()

	v.makeUI(p)

	return p
}

func Test_presenter_setInputLabel(t *testing.T) {
	p := presenterTestSetup()

	var have string = "input.mp4"
	var want string = "input.mp4"

	p.setInputLabel(have)

	if p.v.inputLabel.Text != want {
		t.Errorf("setInputLabel(%s) != %s, actual = %s", have, want, p.v.inputLabel.Text)
	}
}

func Test_presenter_setOutputLabel(t *testing.T) {
	p := presenterTestSetup()

	var have string = "output.mp4"
	var want string = "output.mp4"

	p.setOutputLabel(have)

	if p.v.outputLabel.Text != want {
		t.Errorf("setOutputLabel(%s) != %s, actual = %s", have, want, p.v.outputLabel.Text)
	}
}

func Test_Presenter_setPassCountLabel(t *testing.T) {
	p := presenterTestSetup()

	var have string = "Pass: 1/2"
	var want string = "Pass: 1/2"

	p.setPassCountLabel(have)

	if p.v.passCountLabel.Text != want {
		t.Errorf("setPassCountLabel(%s) != %s, actual = %s", have, want, p.v.passCountLabel.Text)
	}
}

func Test_onCloseClicked(t *testing.T) {
	p := presenterTestSetup()

	var want programState = idle

	p.onCloseClicked()

	if programState(p.m.currentState.Load()) != want {
		t.Errorf("onCloseClicked() != idle")
	}
}

func Test_clearProgress(t *testing.T) {
	p := presenterTestSetup()

	p.clearProgress()

	if p.v.progressStatus.Text != "Status: STARTING" {
		t.Errorf("clearProgress() did not reset progressStatus, actual = %s", p.v.progressStatus.Text)
	}
	if p.v.passCountLabel.Text != "Pass: / " {
		t.Errorf("clearProgress() did not reset passCountLabel, actual = %s", p.v.passCountLabel.Text)
	}
	if p.v.etaCounterLabel.Text != "ETA: " {
		t.Errorf("clearProgress() did not reset etaCounterLabel, actual = %s", p.v.etaCounterLabel.Text)
	}
	if p.v.progressBar.Value != 0 {
		t.Errorf("clearProgress() did not reset progressBar, actual = %f", p.v.progressBar.Value)
	}

	if p.m.progressInfomation.State != "" {
		t.Errorf("clearProgress() did not reset programInformation, actual = %s", p.m.progressInfomation.State)
	}
}

func Test_onEncoderTypeRadioClicked(t *testing.T) {
	p := presenterTestSetup()

	var have_1 string = "Software/CPU Based"
	var want_1 int = 0

	var have_2 string = "GPU Hardware Accelerated"
	var want_2 int = 1

	p.onEncoderTypeRadioClicked(have_1)

	if p.m.hardwareType != want_1 {
		t.Errorf("onEncoderTypeRadioClicked(%s) != %d, actual %d", have_1, want_1, p.m.hardwareType)
	}

	p.onEncoderTypeRadioClicked(have_2)

	if p.m.hardwareType != want_2 {
		t.Errorf("onEncoderTypeRadioClicked(%s) != %d, actual %d", have_2, want_2, p.m.hardwareType)
	}
}

func Test_onSoftwareRadioClicked(t *testing.T) {
	p := presenterTestSetup()

	var have_1 string = "x264/AVC"
	var want_1 int = 0

	var have_2 string = "x265/HEVC"
	var want_2 int = 1

	var have_3 string = "VP9"
	var want_3 int = 2

	var have_4 string = "AV1"
	var want_4 int = 3

	var have_5 string = ""
	var want_5 int = -1

	p.onSoftwareRadioClicked(have_1)
	if p.m.softwareCodec != want_1 {
		t.Errorf("onSoftwareRadioClicked(%s) != %d, actual = %d", have_1, want_1, p.m.softwareCodec)
	}

	p.onSoftwareRadioClicked(have_2)
	if p.m.softwareCodec != want_2 {
		t.Errorf("onSoftwareRadioClicked(%s) != %d, actual = %d", have_2, want_2, p.m.softwareCodec)
	}

	p.onSoftwareRadioClicked(have_3)
	if p.m.softwareCodec != want_3 {
		t.Errorf("onSoftwareRadioClicked(%s) != %d, actual = %d", have_3, want_3, p.m.softwareCodec)
	}

	p.onSoftwareRadioClicked(have_4)
	if p.m.softwareCodec != want_4 {
		t.Errorf("onSoftwareRadioClicked(%s) != %d, actual = %d", have_4, want_4, p.m.softwareCodec)
	}

	p.onSoftwareRadioClicked(have_5)
	if p.m.softwareCodec != want_5 {
		t.Errorf("onSoftwareRadioClicked(%s) != %d, actual = %d", have_5, want_5, p.m.softwareCodec)
	}
}

func Test_onHardwareSelectClicked(t *testing.T) {
	p := presenterTestSetup()

	var have_1 string = "No Video Encoder Hardware Detected"
	var want_1 int = -1

	var have_2 string = "Nvidia NVENC H.264"
	var want_2 int = 0

	var have_3 string = "Nvidia NVENC H.265"
	var want_3 int = 1

	var have_4 string = "Nvidia NVENC AV1"
	var want_4 int = 2

	var have_5 string = "AMD H.264"
	var want_5 int = 3

	var have_6 string = "AMD H.265"
	var want_6 int = 4

	var have_7 string = "AMD AV1"
	var want_7 int = 5

	var have_8 string = "Intel QSV H.264"
	var want_8 int = 6

	var have_9 string = "Intel QSV H.265"
	var want_9 int = 7

	var have_10 string = "Intel QSV AV1"
	var want_10 int = 8

	var have_11 string = ""
	var want_11 int = -1

	p.onHardwareSelectClicked(have_1)
	if p.m.hardwareCodec != want_1 {
		t.Errorf("onHardwareSelectClicked(%s) != %d, actual = %d", have_1, want_1, p.m.hardwareCodec)
	}

	p.onHardwareSelectClicked(have_2)
	if p.m.hardwareCodec != want_2 {
		t.Errorf("onHardwareSelectClicked(%s) != %d, actual = %d", have_2, want_2, p.m.hardwareCodec)
	}

	p.onHardwareSelectClicked(have_3)
	if p.m.hardwareCodec != want_3 {
		t.Errorf("onHardwareSelectClicked(%s) != %d, actual = %d", have_3, want_3, p.m.hardwareCodec)
	}

	p.onHardwareSelectClicked(have_4)
	if p.m.hardwareCodec != want_4 {
		t.Errorf("onHardwareSelectClicked(%s) != %d, actual = %d", have_4, want_4, p.m.hardwareCodec)
	}

	p.onHardwareSelectClicked(have_5)
	if p.m.hardwareCodec != want_5 {
		t.Errorf("onHardwareSelectClicked(%s) != %d, actual = %d", have_5, want_5, p.m.hardwareCodec)
	}

	p.onHardwareSelectClicked(have_6)
	if p.m.hardwareCodec != want_6 {
		t.Errorf("onHardwareSelectClicked(%s) != %d, actual = %d", have_6, want_6, p.m.hardwareCodec)
	}

	p.onHardwareSelectClicked(have_7)
	if p.m.hardwareCodec != want_7 {
		t.Errorf("onHardwareSelectClicked(%s) != %d, actual = %d", have_7, want_7, p.m.hardwareCodec)
	}

	p.onHardwareSelectClicked(have_8)
	if p.m.hardwareCodec != want_8 {
		t.Errorf("onHardwareSelectClicked(%s) != %d, actual = %d", have_8, want_8, p.m.hardwareCodec)
	}

	p.onHardwareSelectClicked(have_9)
	if p.m.hardwareCodec != want_9 {
		t.Errorf("onHardwareSelectClicked(%s) != %d, actual = %d", have_9, want_9, p.m.hardwareCodec)
	}

	p.onHardwareSelectClicked(have_10)
	if p.m.hardwareCodec != want_10 {
		t.Errorf("onHardwareSelectClicked(%s) != %d, actual = %d", have_10, want_10, p.m.hardwareCodec)
	}

	p.onHardwareSelectClicked(have_11)
	if p.m.hardwareCodec != want_11 {
		t.Errorf("onHardwareSelectClicked(%s) != %d, actual = %d", have_11, want_11, p.m.hardwareCodec)
	}

}

func Test_onFpsClicked(t *testing.T) {
	p := presenterTestSetup()

	var have_1 string = "Original"
	var want_1 int = 0

	var have_2 string = "30"
	var want_2 int = 1

	var have_3 string = "60"
	var want_3 int = 2

	var have_4 string = ""
	var want_4 int = -1

	p.onFpsClicked(have_1)
	if p.m.fps != want_1 {
		t.Errorf("onFpsClicked(%s) != %d, actual = %d", have_1, want_1, p.m.fps)
	}

	p.onFpsClicked(have_2)
	if p.m.fps != want_2 {
		t.Errorf("onFpsClicked(%s) != %d, actual = %d", have_2, want_2, p.m.fps)
	}

	p.onFpsClicked(have_3)
	if p.m.fps != want_3 {
		t.Errorf("onFpsClicked(%s) != %d, actual = %d", have_3, want_3, p.m.fps)
	}

	p.onFpsClicked(have_4)
	if p.m.fps != want_4 {
		t.Errorf("onFpsClicked(%s) != %d, actual = %d", have_4, want_4, p.m.fps)
	}
}

func Test_onResolutionClicked(t *testing.T) {
	p := presenterTestSetup()

	var have_1 string = "Original"
	var want_1 int = 0

	var have_2 string = "480p"
	var want_2 int = 1

	var have_3 string = "720p"
	var want_3 int = 2

	var have_4 string = "1080p"
	var want_4 int = 3

	var have_5 string = "1440p"
	var want_5 int = 4

	var have_6 string = "2160p"
	var want_6 int = 5

	var have_7 string = ""
	var want_7 int = -1

	p.onResolutionClicked(have_1)
	if p.m.resolution != want_1 {
		t.Errorf("onResolutionClicked(%s) != %d, actual = %d", have_1, want_1, p.m.resolution)
	}

	p.onResolutionClicked(have_2)
	if p.m.resolution != want_2 {
		t.Errorf("onResolutionClicked(%s) != %d, actual = %d", have_2, want_2, p.m.resolution)
	}

	p.onResolutionClicked(have_3)
	if p.m.resolution != want_3 {
		t.Errorf("onResolutionClicked(%s) != %d, actual = %d", have_3, want_3, p.m.resolution)
	}

	p.onResolutionClicked(have_4)
	if p.m.resolution != want_4 {
		t.Errorf("onResolutionClicked(%s) != %d, actual = %d", have_4, want_4, p.m.resolution)
	}

	p.onResolutionClicked(have_5)
	if p.m.resolution != want_5 {
		t.Errorf("onResolutionClicked(%s) != %d, actual = %d", have_5, want_5, p.m.resolution)
	}

	p.onResolutionClicked(have_6)
	if p.m.resolution != want_6 {
		t.Errorf("onResolutionClicked(%s) != %d, actual = %d", have_6, want_6, p.m.resolution)
	}

	p.onResolutionClicked(have_7)
	if p.m.resolution != want_7 {
		t.Errorf("onResolutionClicked(%s) != %d, actual = %d", have_7, want_7, p.m.resolution)
	}
}

func Test_onLogCheckToggle(t *testing.T) {
	p := presenterTestSetup()

	var have_1 bool = true
	var want_1 bool = true

	var have_2 bool = false
	var want_2 bool = false

	p.onLogCheckToggle(have_1)
	if p.m.logging != want_1 {
		t.Errorf("onLogCheckToggle(%t) != %t, actual = %t", have_1, want_1, p.m.logging)
	}

	p.onLogCheckToggle(have_2)
	if p.m.logging != want_2 {
		t.Errorf("onLogCheckToggle(%t) != %t, actual = %t", have_2, want_2, p.m.logging)
	}
}

func Test_onNotificationToggle(t *testing.T) {
	p := presenterTestSetup()

	var have_1 bool = true
	var want_1 bool = true

	var have_2 bool = false
	var want_2 bool = false

	p.onNotificationToggle(have_1)
	if p.m.notifications != want_1 {
		t.Errorf("onNotificationToggle(%t) != %t, actual = %t", have_1, want_1, p.m.notifications)
	}

	p.onNotificationToggle(have_2)
	if p.m.notifications != want_2 {
		t.Errorf("onNotificationToggle(%t) != %t, actual = %t", have_2, want_2, p.m.notifications)
	}
}
