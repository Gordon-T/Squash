package main

import (
	"testing"

	"fyne.io/fyne/v2/storage"
)

func Test_URIConvert_Windows(t *testing.T) {

	var have string = "C:/%userprofile%/input.mp4"
	have_filepath := storage.NewFileURI(have)

	var want_1 string = "C:/%userprofile%/input.mp4"
	var want_2 string = "input.mp4"
	var want_3 string = ".mp4"

	actual := URIConvert(have_filepath)

	if actual.filePath != want_1 {
		t.Errorf("URIConvert(%s).filePath != %s, actual = %s", have, want_1, actual.filePath)
	}
	if actual.fileName != want_2 {
		t.Errorf("URIConvert(%s).fileName != %s, actual = %s", have, want_2, actual.fileName)
	}
	if actual.fileExtension != want_3 {
		t.Errorf("URIConvert(%s).fileExtension != %s, actual = %s", have, want_3, actual.fileExtension)
	}
}

func Test_addFileSuffix(t *testing.T) {
	var have_1 string = "C:/%userprofile%/input.mp4"
	var have_2 string = "_squashed"
	have_filepath := storage.NewFileURI(have_1)

	var want_1 string = "C:/%userprofile%/input_squashed.mp4"
	var want_2 string = "input_squashed.mp4"
	var want_3 string = ".mp4"

	actual_1 := URIConvert(have_filepath).addFileSuffix(have_2)

	if actual_1.filePath != want_1 {
		t.Errorf("URIConvert(%s).filePath != %s, actual = %s", have_1, want_1, actual_1.filePath)
	}
	if actual_1.fileName != want_2 {
		t.Errorf("URIConvert(%s).fileName != %s, actual = %s", have_1, want_2, actual_1.fileName)
	}
	if actual_1.fileExtension != want_3 {
		t.Errorf("URIConvert(%s).fileExtension != %s, actual = %s", have_1, want_3, actual_1.fileExtension)
	}

	var have_3 = "C:/%userprofile%/input"
	var have_4 string = "_squashed"
	have_filepath = storage.NewFileURI(have_3)

	var want_4 string = "C:/%userprofile%/input.mp4"
	var want_5 string = "input.mp4"
	var want_6 string = ".mp4"

	actual_2 := URIConvert(have_filepath).addFileSuffix(have_4)

	if actual_2.filePath != want_4 {
		t.Errorf("URIConvert(%s).filePath != %s, actual = %s", have_3, want_4, actual_2.filePath)
	}
	if actual_2.fileName != want_5 {
		t.Errorf("URIConvert(%s).fileName != %s, actual = %s", have_3, want_5, actual_2.fileName)
	}
	if actual_2.fileExtension != want_6 {
		t.Errorf("URIConvert(%s).fileExtension != %s, actual = %s", have_3, want_6, actual_2.fileExtension)
	}
}
