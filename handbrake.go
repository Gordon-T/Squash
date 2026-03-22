package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/Gordon-T/handbrake-go"
)

type progressInfo struct {
	pass        int
	percent     float64
	status      string
	totalPasses int
}

var progressInfomation = new(progressInfo)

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

func ticksToSeconds(t int) float32 {
	return float32(t / 90000)
}

func progressFunc(j *handbrake.HbJob) {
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
	}
	p := hbProgress{}
	json.Unmarshal(j.GetProgress(), &p)
	fmt.Printf("Pass %d/%d\nProgress: %f\n", p.Working.Pass, p.Working.PassCount, p.Working.Progress)
	progressInfomation.pass = p.Working.Pass
	progressInfomation.totalPasses = p.Working.PassCount
	progressInfomation.percent = float64(p.Working.Progress)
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
	if codec > 2 { // GPU Encode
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
