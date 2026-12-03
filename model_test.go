package main

import (
	"testing"
)

func Test_setSoftwareEncoderType(t *testing.T) {
	m := modelInit()

	var have string = "x264/AVC"
	var want int = 0

	m.setSoftwareEncoderType(have)
	if m.softwareCodec != want {
		t.Errorf("setSoftwareEncoderType(%s) != %d", have, want)
	}

	have = "x265/HEVC"
	want = 1
	m.setSoftwareEncoderType(have)
	if m.softwareCodec != want {
		t.Errorf("setSoftwareEncoderType(%s) != %d", have, want)
	}

	have = "VP9"
	want = 2
	m.setSoftwareEncoderType(have)
	if m.softwareCodec != want {
		t.Errorf("setSoftwareEncoderType(%s) != %d", have, want)
	}

	have = "AV1"
	want = 3
	m.setSoftwareEncoderType(have)
	if m.softwareCodec != want {
		t.Errorf("setSoftwareEncoderType(%s) != %d", have, want)
	}

	have = ""
	want = -1
	m.setSoftwareEncoderType(have)
	if m.softwareCodec != want {
		t.Errorf("setSoftwareEncoderType(%s) != %d", have, want)
	}

	have = "12345"
	want = -1
	m.setSoftwareEncoderType(have)
	if m.softwareCodec != want {
		t.Errorf("setSoftwareEncoderType(%s) != %d", have, want)
	}

	have = "hello world"
	want = -1
	m.setSoftwareEncoderType(have)
	if m.softwareCodec != want {
		t.Errorf("setSoftwareEncoderType(%s) != %d", have, want)
	}
}

func Test_setHardwareEncoderType(t *testing.T) {
	m := modelInit()

	var have string = "No Video Encoder Hardware Detected"
	var want int = -1

	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "Nvidia NVENC H.264"
	want = 0
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "Nvidia NVENC H.265"
	want = 1
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "Nvidia NVENC AV1"
	want = 2
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "AMD H.264"
	want = 3
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "AMD H.265"
	want = 4
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "AMD AV1"
	want = 5
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "Intel QSV H.264"
	want = 6
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "Intel QSV H.265"
	want = 7
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "Intel QSV AV1"
	want = 8
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = ""
	want = -1
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "          "
	want = -1
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "12345"
	want = -1
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}
}

func Test_setFps(t *testing.T) {
	m := modelInit()

	var have string = "Original"
	var want int = 0
	m.setFps(have)
	if m.fps != want {
		t.Errorf("setFps(%s) != %d", have, want)
	}

	have = "30"
	want = 1
	m.setFps(have)
	if m.fps != want {
		t.Errorf("setFps(%s) != %d", have, want)
	}

	have = "60"
	want = 2
	m.setFps(have)
	if m.fps != want {
		t.Errorf("setFps(%s) != %d", have, want)
	}
}

func Test_setResolution(t *testing.T) {
	m := modelInit()

	var have string = "Original"
	var want int = 0
	m.setResolution(have)
	if m.resolution != want {
		t.Errorf("setResolution(%s) != %d", have, want)
	}

	have = "480p"
	want = 1
	m.setResolution(have)
	if m.resolution != want {
		t.Errorf("setResolution(%s) != %d", have, want)
	}

	have = "720p"
	want = 2
	m.setResolution(have)
	if m.resolution != want {
		t.Errorf("setResolution(%s) != %d", have, want)
	}

	have = "1080p"
	want = 3
	m.setResolution(have)
	if m.resolution != want {
		t.Errorf("setResolution(%s) != %d", have, want)
	}

	have = "1440p"
	want = 4
	m.setResolution(have)
	if m.resolution != want {
		t.Errorf("setResolution(%s) != %d", have, want)
	}

	have = "2160p"
	want = 5
	m.setResolution(have)
	if m.resolution != want {
		t.Errorf("setResolution(%s) != %d", have, want)
	}

	have = ""
	want = -1
	m.setResolution(have)
	if m.resolution != want {
		t.Errorf("setResolution(%s) != %d", have, want)
	}

	have = "        "
	want = -1
	m.setResolution(have)
	if m.resolution != want {
		t.Errorf("setResolution(%s) != %d", have, want)
	}

	have = "12345"
	want = -1
	m.setResolution(have)
	if m.resolution != want {
		t.Errorf("setResolution(%s) != %d", have, want)
	}
}

func Test_setEncoderType(t *testing.T) {
	m := modelInit()

	var have int = 2
	var want int = 2
	m.setEncoderType(have)
	if m.hardwareType != want {
		t.Errorf("setEncoderType(%d) != %d", have, want)
	}
}

func Test_setFilesize(t *testing.T) {
	m := modelInit()

	var have string = "10"
	var want float64 = 10
	m.setFilesize(have)
	if m.filesize != want {
		t.Errorf("setFilesize(%s) != %f", have, want)
	}

	have = "10"
	want = 10
	m.setFilesize(have)
	if m.filesize != want {
		t.Errorf("setFilesize(%s) != %f", have, want)
	}

	have = "20.5"
	want = 20.5
	m.setFilesize(have)
	if m.filesize != want {
		t.Errorf("setFilesize(%s) != %f", have, want)
	}

	have = "a"
	want = 20.5
	err := m.setFilesize(have)
	if err == nil {
		t.Errorf("setFilesize(%s) == %f", have, want)
	}
	if m.filesize != want {
		t.Errorf("setFilesize(%s) != %f", have, want)
	}

	have = ""
	want = 20.5
	err = m.setFilesize(have)
	if err == nil {
		t.Errorf("setFilesize(%s) == %f", have, want)
	}
	if m.filesize != want {
		t.Errorf("setFilesize(%s) != %f", have, want)
	}

	have = "10a"
	want = 20.5
	err = m.setFilesize(have)
	if err == nil {
		t.Errorf("setFilesize(%s) == %f", have, want)
	}
	if m.filesize != want {
		t.Errorf("setFilesize(%s) != %f", have, want)
	}

	have = "a10"
	want = 20.5
	err = m.setFilesize(have)
	if err == nil {
		t.Errorf("setFilesize(%s) == %f", have, want)
	}
	if m.filesize != want {
		t.Errorf("setFilesize(%s) != %f", have, want)
	}
}

func Test_setLogCheck(t *testing.T) {
	m := modelInit()

	var have bool = true
	var want bool = true
	m.setLogCheck(have)
	if m.logging != want {
		t.Errorf("setFilesize(%t) != %t", have, want)
	}

	have = false
	want = false
	m.setLogCheck(have)
	if m.logging != want {
		t.Errorf("setFilesize(%t) != %t", have, want)
	}
}

func Test_setNotificationCheck(t *testing.T) {
	m := modelInit()

	var have bool = true
	var want bool = true
	m.setNotificationCheck(have)
	if m.notifications != want {
		t.Errorf("setNotification(%t) != %t", have, want)
	}

	have = false
	want = false
	m.setNotificationCheck(have)
	if m.notifications != want {
		t.Errorf("setNotification(%t) != %t", have, want)
	}
}

func Test_setInputFile(t *testing.T) {
	m := modelInit()

	f := new(fileURI)
	var have string = "input.mp4"
	var want string = "input.mp4"
	f.fileName = have
	m.setInputFile(f)
	if m.inputFile.fileName != want {
		t.Errorf("setInputFile(%s) != %s", have, want)
	}
}

func Test_setOutputFile(t *testing.T) {
	m := modelInit()

	f := new(fileURI)
	var have string = "output.mp4"
	var want string = "output.mp4"
	f.fileName = have
	m.setOutputFile(f)
	if m.outputFile.fileName != want {
		t.Errorf("setOutputFile(%s) != %s", have, want)
	}
}

func Test_setHandBrakePath(t *testing.T) {
	m := modelInit()

	var have string = "HandBrake"
	var want string = "HandBrake"

	m.setHandBrakePath(have)
	if m.hbPath != want {
		t.Errorf("setHandBrakePath(%s) != %s", have, want)
	}
}

func Test_getSoftwareEncoderType(t *testing.T) {
	p := presenterTestSetup()

	var have_1 int = 0
	var want_1 string = "x264/AVC"

	var have_2 int = 1
	var want_2 string = "x265/HEVC"

	var have_3 int = 2
	var want_3 string = "VP9"

	var have_4 int = 3
	var want_4 string = "AV1"

	var have_5 int = 50
	var want_5 string = ""

	if p.m.getSoftwareEncoderType(have_1) != want_1 {
		t.Errorf("getSoftwareEncoderType(%d) != %s, actual = %s", have_1, want_1, p.m.getSoftwareEncoderType(have_1))
	}

	if p.m.getSoftwareEncoderType(have_2) != want_2 {
		t.Errorf("getSoftwareEncoderType(%d) != %s, actual = %s", have_2, want_2, p.m.getSoftwareEncoderType(have_2))
	}

	if p.m.getSoftwareEncoderType(have_3) != want_3 {
		t.Errorf("getSoftwareEncoderType(%d) != %s, actual = %s", have_3, want_3, p.m.getSoftwareEncoderType(have_3))
	}

	if p.m.getSoftwareEncoderType(have_4) != want_4 {
		t.Errorf("getSoftwareEncoderType(%d) != %s, actual = %s", have_4, want_4, p.m.getSoftwareEncoderType(have_4))
	}

	if p.m.getSoftwareEncoderType(have_5) != want_5 {
		t.Errorf("getSoftwareEncoderType(%d) != %s, actual = %s", have_5, want_5, p.m.getSoftwareEncoderType(have_4))
	}
}

func Test_getHardwareEncoderType(t *testing.T) {
	p := presenterTestSetup()

	var have_1 int = -1
	var want_1 string = "No Video Encoder Hardware Detected"

	var have_2 int = 0
	var want_2 string = "Nvidia NVENC H.264"

	var have_3 int = 1
	var want_3 string = "Nvidia NVENC H.265"

	var have_4 int = 2
	var want_4 string = "Nvidia NVENC AV1"

	var have_5 int = 3
	var want_5 string = "AMD H.264"

	var have_6 int = 4
	var want_6 string = "AMD H.265"

	var have_7 int = 5
	var want_7 string = "AMD AV1"

	var have_8 int = 6
	var want_8 string = "Intel QSV H.264"

	var have_9 int = 7
	var want_9 string = "Intel QSV H.265"

	var have_10 int = 8
	var want_10 string = "Intel QSV AV1"

	var have_11 int = 9
	var want_11 string = ""

	if p.m.getHardwareEncoderType(have_1) != want_1 {
		t.Errorf("getHardwareEncoderType(%d) != %s, actual = %s", have_1, want_1, p.m.getHardwareEncoderType(have_1))
	}
	if p.m.getHardwareEncoderType(have_2) != want_2 {
		t.Errorf("getHardwareEncoderType(%d) != %s, actual = %s", have_2, want_2, p.m.getHardwareEncoderType(have_2))
	}
	if p.m.getHardwareEncoderType(have_3) != want_3 {
		t.Errorf("getHardwareEncoderType(%d) != %s, actual = %s", have_3, want_3, p.m.getHardwareEncoderType(have_3))
	}
	if p.m.getHardwareEncoderType(have_4) != want_4 {
		t.Errorf("getHardwareEncoderType(%d) != %s, actual = %s", have_4, want_4, p.m.getHardwareEncoderType(have_4))
	}
	if p.m.getHardwareEncoderType(have_5) != want_5 {
		t.Errorf("getHardwareEncoderType(%d) != %s, actual = %s", have_5, want_5, p.m.getHardwareEncoderType(have_5))
	}
	if p.m.getHardwareEncoderType(have_6) != want_6 {
		t.Errorf("getHardwareEncoderType(%d) != %s, actual = %s", have_6, want_6, p.m.getHardwareEncoderType(have_6))
	}
	if p.m.getHardwareEncoderType(have_7) != want_7 {
		t.Errorf("getHardwareEncoderType(%d) != %s, actual = %s", have_7, want_7, p.m.getHardwareEncoderType(have_7))
	}
	if p.m.getHardwareEncoderType(have_8) != want_8 {
		t.Errorf("getHardwareEncoderType(%d) != %s, actual = %s", have_8, want_8, p.m.getHardwareEncoderType(have_8))
	}
	if p.m.getHardwareEncoderType(have_9) != want_9 {
		t.Errorf("getHardwareEncoderType(%d) != %s, actual = %s", have_8, want_8, p.m.getHardwareEncoderType(have_8))
	}
	if p.m.getHardwareEncoderType(have_10) != want_10 {
		t.Errorf("getHardwareEncoderType(%d) != %s, actual = %s", have_8, want_8, p.m.getHardwareEncoderType(have_8))
	}
	if p.m.getHardwareEncoderType(have_11) != want_11 {
		t.Errorf("getHardwareEncoderType(%d) != %s, actual = %s", have_8, want_8, p.m.getHardwareEncoderType(have_8))
	}

}

func Test_saveModel(t *testing.T) {
	p := presenterTestSetup()

	have := p.m.saveModel()

	if have != nil {
		t.Errorf("saveModel failed: %s", have)
	}
}
