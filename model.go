package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/Gordon-T/handbrake-go"
)

type programState int32

type model struct {
	currentState       atomic.Int32
	hbPath             string
	hardwareType       int
	inputFile          *fileURI
	outputFile         *fileURI
	softwareCodec      int
	hardwareCodec      int
	fps                int
	resolution         int
	filesize           float64
	hwSupport          map[string]bool
	cancel             context.CancelFunc
	progressInfomation *hbProgress
	systemOS           string

	logging       bool
	notifications bool
}

const (
	idle programState = iota
	scanning
	encoding
	finished
	cancelled
	encodeError
	setup
)

func (m *model) setState(newState programState) {
	m.currentState.Store(int32(newState))
}

func (m *model) getState() programState {
	return programState(m.currentState.Load())
}

type hbProgress struct {
	State   string // WORKING | WORKDONE
	Working struct {
		ETASeconds int
		Hours      int
		Minutes    int
		Pass       int
		PassCount  int
		PassID     int
		Paused     bool
		Progress   float32
		Rate       float32
		RateAvg    float32
		Seconds    int
		SequenceID int
	}
	mu sync.Mutex
}

type fileURI struct {
	filePath      string
	fileName      string
	fileExtension string
}

type Settings struct {
	ConfigVersion   string `json:"Config Version"`
	VideoCompressor struct {
		HardwareType  int     `json:"Hardware Type"`
		SoftwareCodec int     `json:"Software Codec"`
		HardwareCodec int     `json:"Hardware Codec"`
		Framerate     int     `json:"Framerate"`
		Resolution    int     `json:"Resolution"`
		Filesize      float64 `json:"File Size"`
	} `json:"Video Compressor"`
	General struct {
		Logging       bool `json:"Logging"`
		Notifications bool `json:"Notifications"`
	} `json:"General Settings"`
}

func (f *fileURI) Path() string {
	return f.filePath
}

func (f *fileURI) Name() string {
	return f.fileName
}

func (f *fileURI) Extension() string {
	return f.fileExtension
}

var softwareCodecs = map[int]string{
	0: "x264",
	1: "x265",
	2: "svt_av1",
}

var hardwareCodecs = map[int]string{
	-1: "No Video Encoder Hardware Detected",
	0:  "nvenc_h264",
	1:  "nvenc_h265",
	2:  "vce_h264",
	3:  "vce_h265",
	4:  "qsv_h264",
	5:  "qsv_h265",
}

type resolutionPreset struct {
	width  string
	height string
}

var rMap = map[int]resolutionPreset{
	0: {width: "", height: ""},
	1: {width: "854", height: "480"},
	2: {width: "1280", height: "720"},
	3: {width: "1920", height: "1080"},
	4: {width: "2560", height: "1440"},
	5: {width: "3840", height: "2160"},
}

var fMap = map[int]string{
	0: "", // Keep source fps
	1: "30",
	2: "60",
}

type videoMetadata struct {
	TitleList []struct {
		AudioList []struct {
			BitRate      int    `json:"BitRate"`
			ChannelCount int    `json:"ChannelCount"`
			CodecName    string `json:"CodecName"`
			SampleRate   int    `json:"SampleRate"`
		} `json:"AudioList"`
		Color struct {
			BitDepth          int    `json:"BitDepth"`
			ChromaSubsampling string `json:"ChromaSubsampling"`
		} `json:"Color"`
		Container string `json:"Container"`
		Duration  struct {
			Hours   int `json:"Hours"`
			Minutes int `json:"Minutes"`
			Seconds int `json:"Seconds"`
			Ticks   int `json:"Ticks"`
		} `json:"Duration"`
		FrameRate struct {
			Den int `json:"Den"`
			Num int `json:"Num"`
		} `json:"FrameRate"`
		Geometry struct {
			Height int `json:"Height"`
			Width  int `json:"Width"`
		} `json:"Geometry"`
		VideoCodec string `json:"VideoCodec"`
	} `json:"TitleList"`
}

func modelInit() *model {
	m := &model{}
	m.progressInfomation = new(hbProgress)
	m.inputFile = new(fileURI)
	m.outputFile = new(fileURI)
	m.filesize = 10
	m.hardwareType = 0
	m.hardwareCodec = 0
	m.softwareCodec = 0
	m.fps = 0
	m.resolution = 0

	m.notifications = true
	return m
}

func (m *model) saveModel() error {
	currentSettings := &Settings{}
	currentSettings.ConfigVersion = "1.0"

	currentSettings.VideoCompressor.Filesize = m.filesize
	currentSettings.VideoCompressor.Framerate = m.fps
	currentSettings.VideoCompressor.Resolution = m.resolution
	currentSettings.VideoCompressor.SoftwareCodec = m.softwareCodec
	currentSettings.VideoCompressor.HardwareCodec = m.hardwareCodec
	currentSettings.VideoCompressor.HardwareType = m.hardwareType

	currentSettings.General.Logging = m.logging
	currentSettings.General.Notifications = m.notifications

	jsonSettings, err := json.MarshalIndent(currentSettings, "", "  ")
	if err != nil {
		return err
	}

	filename := "Squash.json"
	err = os.WriteFile(filename, jsonSettings, 0644)
	if err != nil {
		return err
	}

	return err
}

func (m *model) loadModel() error {
	file, err := os.ReadFile("./Squash.json")
	if err != nil {
		fmt.Println(err)
		return err
	}
	if !json.Valid(file) {
		fmt.Println(err)
		return err
	}

	var settings Settings

	err = json.Unmarshal(file, &settings)
	if err != nil {
		fmt.Println(err)
		return err
	}

	if settings.VideoCompressor.HardwareType < 0 || settings.VideoCompressor.HardwareType > 1 {
		return errors.New("Error Loading Settings: Hardware Type settings value is invalid")
	} else if settings.VideoCompressor.SoftwareCodec < 0 || settings.VideoCompressor.SoftwareCodec > 2 {
		return errors.New("Software Codec settings value is invalid")
	} else if settings.VideoCompressor.HardwareCodec < -1 || settings.VideoCompressor.HardwareCodec > 5 {
		return errors.New("Hardware Codec settings value is invalid")
	} else if settings.VideoCompressor.Framerate < 0 || settings.VideoCompressor.Framerate > 2 {
		return errors.New("FPS settings value is invalid")
	} else if settings.VideoCompressor.Resolution < 0 || settings.VideoCompressor.Resolution > 5 {
		return errors.New("Resolution settings value is invalid")
	}

	m.hardwareType = settings.VideoCompressor.HardwareType
	m.softwareCodec = settings.VideoCompressor.SoftwareCodec
	m.hardwareCodec = settings.VideoCompressor.HardwareCodec
	m.fps = settings.VideoCompressor.Framerate
	m.resolution = settings.VideoCompressor.Resolution
	m.filesize = settings.VideoCompressor.Filesize

	m.logging = settings.General.Logging
	m.notifications = settings.General.Notifications

	fmt.Printf("%v\n", settings)

	return err
}

func (m *model) checkHardware() []string {
	hw, err := handbrake.HardwareCheck(m.hbPath, true) // map[nvenc:true qsv:false vce:false vcn:false]
	if err != nil {
		fmt.Println(err)
	}
	m.hwSupport = hw

	var s []string
	if hw["nvenc"] {
		s = append(s, "Nvidia NVENC H.264", "Nvidia NVENC H.265")
	}
	if hw["vce"] || hw["vcn"] { // NOTE: HandBrakeCLI supports only shows "vce" codecs if its actually vcn that is supported
		s = append(s, "AMD VCN H.264", "AMD VCN H.265")
	}
	if hw["qsv"] {
		s = append(s, "Intel QSV H.264", "Intel QSV H.265")
	}
	if len(s) == 0 {
		s = append(s, "No Video Encoder Hardware Detected")
	}

	return s
}

func (m *model) setSoftwareEncoderType(s string) {
	switch s {
	case "x264/AVC":
		m.softwareCodec = 0
	case "x265/HEVC":
		m.softwareCodec = 1
	case "AV1":
		m.softwareCodec = 2
	default:
		m.softwareCodec = -1
	}
}

// Used for retrieving model info
func (m *model) getSoftwareEncoderType(i int) string {
	switch i {
	case 0:
		return "x264/AVC"
	case 1:
		return "x265/HEVC"
	case 2:
		return "AV1"
	default:
		return ""
	}
}

func (m *model) getHardwareEncoderType(i int) string {
	switch i {
	case -1:
		return "No Video Encoder Hardware Detected"
	case 0:
		return "Nvidia NVENC H.264"
	case 1:
		return "Nvidia NVENC H.265"
	case 2:
		return "AMD VCN H.264"
	case 3:
		return "AMD VCN H.265"
	case 4:
		return "Intel QSV H.264"
	case 5:
		return "Intel QSV H.265"
	default:
		return ""
	}
}

func (m *model) setHardwareEncoderType(s string) {
	switch s {
	case "No Video Encoder Hardware Detected":
		m.hardwareCodec = -1
	case "Nvidia NVENC H.264":
		m.hardwareCodec = 0
	case "Nvidia NVENC H.265":
		m.hardwareCodec = 1
	case "AMD VCN H.264":
		m.hardwareCodec = 2
	case "AMD VCN H.265":
		m.hardwareCodec = 3
	case "Intel QSV H.264":
		m.hardwareCodec = 4
	case "Intel QSV H.265":
		m.hardwareCodec = 5
	default:
		m.hardwareCodec = -1
	}
}

func (m *model) setFps(s string) {
	switch s {
	case "Original":
		m.fps = 0
	case "30":
		m.fps = 1
	case "60":
		m.fps = 2
	default:
		m.fps = -1
	}
}

func (m *model) setResolution(s string) {
	switch s {
	case "Original":
		m.resolution = 0
	case "480p":
		m.resolution = 1
	case "720p":
		m.resolution = 2
	case "1080p":
		m.resolution = 3
	case "1440p":
		m.resolution = 4
	case "2160p":
		m.resolution = 5
	default:
		m.resolution = -1
	}
}

func (m *model) setEncoderType(i int) {
	m.hardwareType = i
}

func (m *model) getEncoderType() int {
	return m.hardwareType
}

func (m *model) getFps() int {
	return m.fps
}

func (m *model) getResolution() int {
	return m.resolution
}

func (m *model) getFilesize() float64 {
	return m.filesize
}

func (m *model) getLogging() bool {
	return m.logging
}

func (m *model) getNotfication() bool {
	return m.notifications
}

func (m *model) getSoftwareCodec() int {
	return m.softwareCodec
}

func (m *model) getHardwareCodec() int {
	return m.hardwareCodec
}

func (m *model) setFilesize(s string) error {
	var mb float64
	var err error
	mb, err = strconv.ParseFloat(s, 32)
	if err != nil {
		return err
	}
	m.filesize = mb
	return err
}

func (m *model) setLogCheck(b bool) {
	m.logging = b
}

func (m *model) setNotificationCheck(b bool) {
	m.notifications = b
}

func (m *model) getCancel() context.CancelFunc {
	return m.cancel
}

func (m *model) setInputFile(f *fileURI) {
	m.inputFile = f
}

func (m *model) setOutputFile(f *fileURI) {
	m.outputFile = f
}

func (m *model) setHandBrakePath(s string) {
	m.hbPath = s
}

func (m *model) getInputName() string {
	return m.inputFile.Name()
}

func (m *model) getOutputName() string {
	return m.outputFile.Name()
}

func (m *model) setCancelFunc(c context.CancelFunc) {
	m.cancel = c
}

// Used to safely retrieve progress info from handbrake-go's GetProgress()
func (m *model) getProgress(j *handbrake.HbJob) {
	m.progressInfomation.mu.Lock()
	defer m.progressInfomation.mu.Unlock()
	json.Unmarshal(j.GetProgress(), &m.progressInfomation)
}

// Exposes progress information to presenter
func (m *model) readProgress() *hbProgress {
	m.progressInfomation.mu.Lock()
	defer m.progressInfomation.mu.Unlock()
	p := m.progressInfomation // TODO: should probably check addresses
	return p
}

func (m *model) resetProgress() {
	m.progressInfomation = new(hbProgress)
}

// Used for retrieving codec name for handbrake
func (m *model) getCodecName() string {
	if m.hardwareType == 0 {
		return softwareCodecs[m.softwareCodec]
	} else {
		return hardwareCodecs[m.hardwareCodec]
	}
}

func (m *model) detectOS() {
	m.systemOS = runtime.GOOS
}

func (m *model) getOS() string {
	return m.systemOS
}

func (m *model) setupHandBrake() error {
	var downloadError error

	switch m.systemOS { // Linux installs via flatpak
	case "windows":
		var downloadFile = "HandBrakeCLI-1.11.1-win-x86_64.zip"
		var downloadLink = "https://github.com/HandBrake/HandBrake/releases/download/1.11.1/HandBrakeCLI-1.11.1-win-x86_64.zip"
		var sha256Checksum = "83f7600fb14375d1a6cb96c37d9ee20a2832afe4ce1d5453a490e08ff5859863"

		// Check if archive is already downloaded
		exist, err := os.Stat(downloadFile)
		if exist == nil || err != nil { // archive doesn't exist, have to download
			downloadError = downloadHttpFile(downloadFile, downloadLink) // TODO: Backup download url?
			if downloadError != nil {
				return downloadError
			}

			check, err := verifyFileChecksum(downloadFile, sha256Checksum)
			if err != nil {
				return err
			}
			if !check {
				return errors.New("Hash mismatch, expected SHA256: " + sha256Checksum)
			}

			err = unzip(downloadFile, ".")
			if err != nil {
				return err
			}
			os.Remove(downloadFile)
			return err
		} else { // Already downloaded, verify first
			check, err := verifyFileChecksum(downloadFile, sha256Checksum)
			if err != nil {
				return err
			}
			if !check { // Checksum check failed so download a fresh copy
				err = downloadHttpFile(downloadFile, downloadLink)
				if err != nil {
					return err
				}
			}

			err = unzip(downloadFile, ".")
			if err != nil {
				return err
			}
			os.Remove(downloadFile)
			return err
		}

	case "darwin":
		var downloadFile = "HandBrakeCLI-1.11.1.dmg"
		var downloadLink = "https://github.com/HandBrake/HandBrake/releases/download/1.11.1/HandBrakeCLI-1.11.1.dmg"
		var sha256Checksum = "1fb6a6ddb386c022b42c440a7b841ea678f0997f3a64211c92bfc3cd78b4fbab"

		// Check if archive is already downloaded
		exist, err := os.Stat(downloadFile)
		fmt.Println(exist.Name())
		if exist == nil || err != nil { // archive doesn't exist, have to download
			downloadError = downloadHttpFile(downloadFile, downloadLink)
			if downloadError != nil {
				return downloadError
			}

			check, err := verifyFileChecksum(downloadFile, sha256Checksum)
			if err != nil {
				return err
			}
			if !check {
				return errors.New("Hash mismatch, expected SHA256: " + sha256Checksum)
			}

			// TODO: figure out dmg files
			// unzip(downloadFile, ".")

			return err
		} else { // Already downloaded, verify first
			check, err := verifyFileChecksum(downloadFile, sha256Checksum)
			if err != nil {
				return err
			}
			if !check { // Checksum check failed so download a fresh copy
				downloadError = downloadHttpFile(downloadFile, downloadLink)
			}

			// TODO: figure out dmg files
			// unzip(downloadFile, ".")
		}

	default:
		return errors.New("Unsupported OS for downloading")
	}

	return nil
}

func (m *model) compress(ctx context.Context, c chan error) error {
	m.setState(scanning)
	meta, err := handbrake.ScanMetadata(m.inputFile.Path(), m.hbPath, true)
	m.setState(encoding)
	if err != nil {
		fmt.Println(err)
		c <- err
		return err
	}
	var metadata = videoMetadata{}
	err = json.Unmarshal(meta, &metadata)
	if err != nil {
		fmt.Println(err)
		c <- err
		return err
	}
	fmt.Printf("Metadata: %v", metadata)

	// TODO: Probably should make this mess more readable
	var fileNameMinusExt = m.inputFile.Path()[len(m.inputFile.Path())-len(m.inputFile.Name()) : len(m.inputFile.Path())-len(m.inputFile.Extension())]
	var fileDirectory = m.inputFile.Path()[:len(m.inputFile.Path())-len(m.inputFile.Name())]
	fmt.Println(fileDirectory)

	// 1. Get duration
	seconds := ticksToSeconds(metadata.TitleList[0].Duration.Ticks)
	fmt.Printf("seconds: %f\n", seconds)

	// 2. Get target file size in megabits
	var mb = m.filesize
	var targetMegabits = float32(mb) * 8000
	fmt.Printf("target mb: %f\n", targetMegabits)

	// 3. Calculate bitrate
	safetyMargin := 0.98
	if m.hardwareType == 1 { // GPU Encode
		safetyMargin = .9
	}

	var videoBitrate = ((targetMegabits / seconds) * float32(safetyMargin)) - 160 // 160 is to account for audio stream
	fmt.Printf("Video Bitrate: %f\n", videoBitrate)
	var properVB = strconv.FormatFloat(float64(videoBitrate), 'f', -1, 32)

	// 4. Setup video codec specific args
	var hbArgs = handbrake.HbArgs{
		"json":            "",
		"optimize":        "",
		"encoder":         m.getCodecName(),
		"encoder-level":   "auto",
		"encoder-profile": "auto",
		"vb":              properVB,
		"crop-mode":       "none",
		"multi-pass":      "",
		"turbo":           "",
	}
	switch m.getCodecName() {
	case "x264":
		hbArgs["encoder-preset"] = "slow"
	case "x265":
		hbArgs["encoder-preset"] = "medium"
	case "svt_av1":
		hbArgs["encoder-preset"] = "4"
	case "nvenc_h264":
		hbArgs["encoder-preset"] = "slowest"
	case "nvenc_h265":
		hbArgs["encoder-preset"] = "slowest"
	case "vce_h264":
		hbArgs["encoder-preset"] = "quality"
	case "vce_h265":
		hbArgs["encoder-preset"] = "quality"
	case "qsv_h264":
		hbArgs["encoder-preset"] = "quality"
	case "qsv_h265":
		hbArgs["encoder-preset"] = "quality"
	case "No Video Encoder Hardware Detected":
		c <- errors.New("No Hardware Video Encoder")
		return errors.New("No Hardware Video Encoder")
	}

	// 5. Check if audio can be remuxed vs reencoded
	if metadata.TitleList[0].AudioList[0].BitRate > 160000 || metadata.TitleList[0].AudioList[0].BitRate == 1 { // audio needs to be re-encoded
		hbArgs["aencoder"] = "opus"
		hbArgs["ab"] = "128"
		hbArgs["arate"] = "auto"
	} else { // audio can be remuxed
		hbArgs["aencoder"] = "copy:opus"
		hbArgs["arate"] = "auto"
	}

	// 6. Apply resolution
	if m.resolution != 0 {
		hbArgs["width"] = rMap[m.resolution].width
		hbArgs["height"] = rMap[m.resolution].height
		fmt.Println("Width: " + rMap[m.resolution].width)
		fmt.Println("Height: " + rMap[m.resolution].height)
	}

	// 7. Apply framerate
	if m.fps != 0 {
		hbArgs["rate"] = fMap[m.fps]
	}

	// 8. Determine output directory and name
	var outputCodecName string
	if m.hardwareType == 0 {
		outputCodecName = softwareCodecs[m.softwareCodec]
	} else {
		outputCodecName = hardwareCodecs[m.hardwareCodec]
	}
	var tempOutputFile = fileDirectory + fileNameMinusExt + "_" + outputCodecName + ".mp4" //m.inputFile.Extension() //TODO: Replace with selected output location

	// 8. Run job
	var j = handbrake.CreateJob(m.inputFile.Path(), tempOutputFile, m.hbPath, hbArgs)
	fmt.Printf("%s\n", hbArgs)
	fmt.Println("OutputFile: " + tempOutputFile)

	err = handbrake.Run(j, true, m.getProgress, ctx)
	if err != nil {
		m.setState(encodeError)
		fmt.Println(err)
		c <- err
		return err
	} else {
		m.setState(finished)
		fmt.Println("job done")
		c <- err
		return err
	}
}
