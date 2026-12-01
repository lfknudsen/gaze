package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"text/tabwriter"

	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"github.com/dustin/go-humanize"
)

func closePipe(r *io.PipeReader, w *io.PipeWriter) {
	_ = r.Close()
	_ = w.Close()
}

type VideoInfo struct {
	Name                   string
	Width, Height, Bitrate int64
	Size                   uint64
	Framerate              float64
}

func getSize(path string) uint64 {
	fileInfo, err := os.Stat(path)
	if err == nil {
		return uint64(fileInfo.Size())
	}
	return 0
}

var rxWidth = regexp.MustCompile(`width=(\d+)`)
var rxHeight = regexp.MustCompile(`height=(\d+)`)
var rxFPS = regexp.MustCompile(`r_frame_rate=(\d*/?\d+)`)
var rxBitrate = regexp.MustCompile(`bit_rate=(\d+)`)

func probe(path string) *VideoInfo {
	cmd := exec.Command("ffprobe",
		"-v", "0",
		"-of", "default=nk=0:nw=1",
		"-select_streams", "v",
		"-show_entries", "stream=width,height,r_frame_rate:format=bit_rate",
		path)

	buffer := make([]byte, 0, 100)
	writer := bytes.NewBuffer(buffer)
	cmd.Stdout = writer
	err := cmd.Run()
	if err != nil {
		log.Fatal(err)
	}

	info := VideoInfo{
		Name: path,
		Size: getSize(path),
	}

	stringVer := writer.String()
	matches := rxWidth.FindStringSubmatch(stringVer)
	if len(matches) > 1 {
		info.Width, _ = strconv.ParseInt(strings.TrimSpace(matches[1]), 10, 64)
	}

	matches = rxHeight.FindStringSubmatch(stringVer)
	if len(matches) > 1 {
		info.Height, _ = strconv.ParseInt(strings.TrimSpace(matches[1]), 10, 64)
	}

	matches = rxFPS.FindStringSubmatch(stringVer)
	if len(matches) > 1 {
		aboveStr, belowStr, _ := strings.Cut(matches[1], "/")
		above, _ := strconv.ParseFloat(strings.TrimSpace(aboveStr), 64)
		below, _ := strconv.ParseFloat(strings.TrimSpace(belowStr), 64)
		info.Framerate = above / below
	}

	matches = rxBitrate.FindStringSubmatch(stringVer)
	if len(matches) > 1 {
		info.Bitrate, _ = strconv.ParseInt(strings.TrimSpace(matches[1]), 10, 64)
	}

	return &info
}

func getBitrate(path string) string {
	cmd := exec.Command("ffprobe",
		"-v", "0",
		"-of", "default=nk=1:nw=1",
		"-show_entries", "format=bit_rate",
		path)
	pipeReader, pipeWriter := io.Pipe()
	cmd.Stdout = pipeWriter
	reader := bufio.NewReader(pipeReader)
	err := cmd.Start()
	if err != nil {
		closePipe(pipeReader, pipeWriter)
		log.Fatal(err)
	}
	capturedOutput, err := reader.ReadString('\n')
	capturedOutput = strings.TrimSpace(capturedOutput)
	closePipe(pipeReader, pipeWriter)
	_ = cmd.Wait()
	if err != nil {
		log.Fatal(err)
	}
	return capturedOutput
}

func printHelp() {
	fmt.Printf("Usage: gaze [OPTIONS]\nOptions:\n")
	flag.PrintDefaults()
}

var sequential = flag.Bool("c", false, "run sequentially")

var sorting = flag.String("s", "na", "how to sort the output. Options are:\n"+
	" 'na': By name, ascending.\n"+
	" 'nd': By name, descending.\n"+
	" 'fa': By fps, ascending.\n"+
	" 'fd': By fps, descending.\n"+
	" 'ba': By bitrate, ascending.\n"+
	" 'bd': By bitrate, descending.\n"+
	" 'ra': By resolution, ascending.\n"+
	" 'rd': By resolution, descending.\n"+
	" 'wa': By width, ascending.\n"+
	" 'wd': By width, descending.\n"+
	" 'ha': By height, ascending.\n"+
	" 'hd': By height, descending.\n")

var help = flag.Bool("h", false, "print this help message and exit")

var accepted = []string{".mp4", ".avi", ".flv", ".mkv", ".mpeg"}

func main() {
	flag.Parse()
	if *help {
		printHelp()
		os.Exit(0)
	}

	dir, err := os.ReadDir(".")
	if err != nil {
		log.Fatal(err)
	}
	names := make([]string, 0, len(dir))
	for _, entry := range dir {
		if slices.Contains(accepted, strings.ToLower(filepath.Ext(entry.Name()))) {
			names = append(names, entry.Name())
		}
	}
	length := len(names)
	if length == 0 {
		fmt.Println("No video files.")
		os.Exit(0)
	}

	infoList := make([]*VideoInfo, len(names))
	if *sequential {
		for i := range names {
			fmt.Printf("\rComputing file %d/%d...", i+1, length)
			infoList[i] = probe(names[i])
		}
		fmt.Print("\r")
	} else {
		fmt.Printf("Computing %d files...", length)
		wg := new(sync.WaitGroup)
		for i := range names {
			wg.Go(func() {
				infoList[i] = probe(names[i])
			})
		}
		wg.Wait()
		fmt.Print("\r")
	}

	sortFunc := selectSortFunction()
	slices.SortFunc(infoList, sortFunc)
	tabber := tabwriter.NewWriter(os.Stdout, 2, 3, 2, ' ', tabwriter.AlignRight)
	_, err = fmt.Fprint(tabber, "BITRATE\tWIDTH\tHEIGHT\tFPS\t\tSIZE\t\tNAME\n")
	if err != nil {
		log.Fatal(err)
	}
	var p = message.NewPrinter(language.English)
	for _, info := range infoList {
		str := p.Sprintf("%d\t%d\t%d\t%d\t\t%s\t\t%s\n",
			info.Bitrate,
			info.Width, info.Height,
			int64(math.Round(info.Framerate)),
			humanize.Bytes(info.Size),
			info.Name)
		_, err = fmt.Fprint(tabber, str)
		if err != nil {
			log.Fatal(err)
		}
	}
	_ = tabber.Flush()
}
