package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
)

// Converts the ticks metric from handbrake's metadata json to seconds for more accurate duration values
func ticksToSeconds(t int) float32 {
	return float32(t / 90000)
}

// Unzips HandBrakeCLI binary in the same directory
func unzip(archive string, out string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()

	for _, f := range reader.File {
		if !strings.Contains(f.Name, "HandBrakeCLI") {
			continue
		}
		filePath := filepath.Join(out, f.Name)

		if !filepath.IsLocal(filePath) {
			continue
		}

		if f.FileInfo().IsDir() {
			os.MkdirAll(filePath, os.ModePerm)
			continue
		}

		err := os.MkdirAll(filepath.Dir(filePath), os.ModePerm)
		if err != nil {
			fmt.Println(err)
			return err

		}

		dstFile, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			fmt.Println(err)
			return err
		}

		fileInArchive, err := f.Open()
		if err != nil {
			fmt.Println(err)
			return err
		}

		if _, err := io.Copy(dstFile, fileInArchive); err != nil {
			fmt.Println(err)
			return err
		}

		dstFile.Close()
		fileInArchive.Close()
	}

	return nil
}

// Deletes
func cleanupSetup() {
	os.Remove("./HandBrakeCLI-1.11.1-win-x86_64.zip")
	os.Remove("./HandBrakeCLI-1.11.1.dmg")
}

// Takes a file path and a SHA256 checksum and checks if the file matches
func verifyFileChecksum(filepath string, checksum string) (bool, error) {
	f, err := os.ReadFile(filepath)
	if err != nil {
		return false, err
	}

	fileChecksum := sha256.Sum256(f)
	if hex.EncodeToString(fileChecksum[:]) != checksum {
		return false, nil
	}

	return true, nil
}

// TODO: Figure out better overall structure for returning and printing errors
//
// Downloads a file given the filename it will be saved as and the URL to download it from
func downloadHttpFile(filename string, url string) (err error) {
	out, err := os.Create(filename)
	if err != nil {
		fmt.Println("Error creating download file")
		return err
	}
	defer out.Close()

	response, err := http.Get(url)
	if err != nil {
		fmt.Println("Failed to download file")
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		fmt.Printf("Server responded with non-200 http code: %d", response.StatusCode)
		return err
	}

	_, err = io.Copy(out, response.Body)
	if err != nil {
		fmt.Println("Failed to write download bytes to output file")
		return err
	}

	return err
}

// Converts file path related parts of a fyne.URI to fileURI
func URIConvert(f fyne.URI) *fileURI {
	var newURI = new(fileURI)
	newURI.filePath = f.Path()
	newURI.fileName = f.Name()
	newURI.fileExtension = f.Extension()

	return newURI
}

func (file *fileURI) addFileSuffix(suffix string) *fileURI {
	if file.fileExtension == "" {
		// Excluding the suffix when a user specifies the file name exactly is intentional
		file.fileExtension = ".mp4"
		file.filePath = file.filePath[:len(file.filePath)-len(file.fileName)] + file.fileName[:len(file.fileName)] + file.fileExtension
		file.fileName = file.fileName[:len(file.fileName)] + file.fileExtension
	} else {
		file.filePath = file.filePath[:len(file.filePath)-len(file.fileName)] + file.fileName[:len(file.fileName)-len(file.fileExtension)] + suffix + file.fileExtension
		file.fileName = file.fileName[:len(file.fileName)-len(file.fileExtension)] + suffix + file.fileExtension
	}

	fmt.Println(file.filePath)
	fmt.Println(file.fileName)
	fmt.Println(file.fileExtension)
	return file
}
