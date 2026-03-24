package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"github.com/Gordon-T/handbrake-go"
	d "github.com/sqweek/dialog"
)

type model struct {
	hardwareType int
	droppedFile  fyne.URI
	outFile      fyne.URI
	dropped      bool
	codec        int
	fps          int
	resolution   int
	encoding     bool
	hwSupport    map[string]bool
}

var hardwareType int
var droppedFile fyne.URI
var outFile fyne.URI
var dropped bool = false
var codec int
var fps int
var resolution int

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

var progressInfomation = new(hbProgress)

var softwareCodecs = map[int]string{
	0: "x264",
	1: "x265",
	2: "svt_av1",
}

var hardwareCodecs = map[int]string{
	0: "nvenc_h264",
	1: "nvenc_h265",
	2: "vce_h264",
	3: "vce_h265",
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
			SampleRate   string `json:"SampleRate"`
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
	return &model{}
}

func (m *model) checkHardware() {
	hw, err := handbrake.HardwareCheck("HandBrakeCLI")
	if err != nil {
		fmt.Println(err)
	}
	m.hwSupport = hw
}

// Sets the selected video file
func selectInput() {
	filename, err := d.File().Filter("Video File", "mp4", "mkv", "webm", "avi", "mov", "wmv").Title("Select a File").Load()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Selected file:", filename)
	filePath := storage.NewFileURI(filename)
	reader, err := storage.Reader(filePath)
	if err != nil {
		fmt.Println(err)
	}
	droppedFile = reader.URI()
	outFile = reader.URI()
}

func selectOutput() {
	filename, err := d.File().Title("Output File Location").Save()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Selected file:", filename)
	filePath := storage.NewFileURI(filename)
	reader, err := storage.Reader(filePath)
	if err != nil {
		fmt.Println(err)
	}
	outFile = reader.URI()
	fmt.Println(outFile.Path())
}

func ticksToSeconds(t int) float32 {
	return float32(t / 90000)
}

func progressFunc(j *handbrake.HbJob) {
	progressInfomation.mu.Lock()
	defer progressInfomation.mu.Unlock()
	json.Unmarshal(j.GetProgress(), &progressInfomation)
}

func readProgress() *hbProgress {
	progressInfomation.mu.Lock()
	defer progressInfomation.mu.Unlock()
	p := progressInfomation // TODO: should probably check addresses
	return p
}

func getCodec() string {
	if hardwareType == 0 {
		return softwareCodecs[codec]
	} else {
		return hardwareCodecs[codec]
	}
}

func compress() {
	encoding = true
	fmt.Println("Starting compress process")
	m, err := handbrake.ScanMetadata(droppedFile.Path(), "HandBrakeCLI")
	if err != nil {
		fmt.Println(err)
	}
	var metadata = videoMetadata{}
	err = json.Unmarshal(m, &metadata)
	fmt.Printf("Metadata: %v", metadata)

	var fileNameMinusExt = droppedFile.Path()[len(droppedFile.Path())-len(droppedFile.Name()) : len(droppedFile.Path())-len(droppedFile.Extension())]
	var fileDirectory = droppedFile.Path()[:len(droppedFile.Path())-len(droppedFile.Name())]
	fmt.Println(fileDirectory)

	// Determine video stream bitrate

	// 1. Get duration
	seconds := ticksToSeconds(metadata.TitleList[0].Duration.Ticks)
	fmt.Printf("seconds: %f\n", seconds)

	// 2. Get target file size in megabits
	var filesizeText = filesize.Text // should also check if text is a valid number
	fmt.Printf("filesizeText %v\n", filesizeText)
	var mb float64
	mb, err = strconv.ParseFloat(filesizeText, 32)
	if err != nil {
		fmt.Println(err)
	}
	var targetMegabits = float32(mb) * 8000
	fmt.Printf("target mb: %f\n", targetMegabits)

	// 3. Calculate bitrate
	safetyMargin := 0.98
	if hardwareType == 1 { // GPU Encode
		safetyMargin = .9
	}

	var videoBitrate = ((targetMegabits / seconds) * float32(safetyMargin)) - 160 // 160 is to account for audio stream
	fmt.Printf("Video Bitrate: %f\n", videoBitrate)
	var properVB = strconv.FormatFloat(float64(videoBitrate), 'f', -1, 32)

	var hbArgs = handbrake.HbArgs{
		"json":            "",
		"optimize":        "",
		"encoder":         getCodec(),
		"encoder-preset":  "7",
		"encoder-level":   "auto",
		"encoder-profile": "auto",
		"vb":              properVB,
		"crop-mode":       "none",
		"multi-pass":      "",
		"turbo":           "",
	}

	// 4. Check if audio can be remuxed vs reencoded
	if metadata.TitleList[0].AudioList[0].BitRate > 160000 { // audio needs to be re-encoded
		hbArgs["aencoder"] = "opus"
		hbArgs["ab"] = "128"
		hbArgs["arate"] = "auto"
	} else { // audio can be remuxed
		hbArgs["aencoder"] = "copy"
	}

	// 5. Apply resolution
	if resolution != 0 {
		hbArgs["width"] = rMap[resolution].width
		hbArgs["height"] = rMap[resolution].height
		fmt.Println("Width: " + rMap[resolution].width)
		fmt.Println("Height: " + rMap[resolution].height)
	}

	// 6. Apply framerate
	if fps != 0 {
		hbArgs["rate"] = fMap[fps]
	}

	var outfile = fileDirectory + fileNameMinusExt + "_" + softwareCodecs[codec] + droppedFile.Extension()
	var j = handbrake.CreateJob(droppedFile.Path(), outfile, "HandBrakeCLI", hbArgs)
	fmt.Printf("%s\n", hbArgs)
	fmt.Println("Outfile: " + outfile)

	var ctx context.Context
	ctx, cancel = context.WithCancel(context.Background())
	err = handbrake.Run(j, false, progressFunc, ctx)
	encoding = false
	if err != nil {
		fmt.Println(err)
		return
	} else {
		fmt.Println("job done")
		return
	}
}
