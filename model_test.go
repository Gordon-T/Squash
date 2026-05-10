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

	have = "AV1"
	want = 2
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

	have = "AMD VCN H.264"
	want = 2
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "AMD VCN H.265"
	want = 3
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "Intel QSV H.264"
	want = 4
	m.setHardwareEncoderType(have)
	if m.hardwareCodec != want {
		t.Errorf("setHardwareEncoderType(%s) != %d", have, want)
	}

	have = "Intel QSV H.265"
	want = 5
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
