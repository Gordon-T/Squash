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
	var have string = "C:/%userprofile%/input.mp4"
	var have_2 string = "_squashed"
	have_filepath := storage.NewFileURI(have)

	var want_1 string = "C:/%userprofile%/input_squashed.mp4"
	var want_2 string = "input_squashed.mp4"
	var want_3 string = ".mp4"

	actual := URIConvert(have_filepath).addFileSuffix(have_2)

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
