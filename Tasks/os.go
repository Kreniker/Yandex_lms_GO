package main

import (
	"bufio"
	"io"
	"os"
	"time"
	"errors"
)

func ReadContent(filename string) string {
	data, err := os.ReadFile(filename)
	if err != nil {
		return ""
	}
	return string(data)
}

func LineByNum(inputFilename string, lineNum int) string {
	if lineNum < 0 {
		return ""
	}
	f, err := os.Open(inputFilename)
	if err != nil {
		return ""
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	curline := 0
	for scanner.Scan() {
		if curline == lineNum {
			return scanner.Text()
		}
		curline++
	}
	return ""
}

func CopyFilePart(inputFilename, outFileName string, startpos int) error {
	fi, err := os.Open(inputFilename)
	if err != nil {
		return err
	}
	defer fi.Close()
	_, err = fi.Seek(int64(startpos), 0)
	if err != nil {
		return err
	}
	fo, err := os.Create(outFileName)
	if err != nil {
		return err
	}
	defer fo.Close()
	_, err = io.Copy(fo, fi)
	if err != nil {
		return err
	}

	return nil
}

func ModifyFile(filename string, pos int, val string) {
	file, err := os.OpenFile(filename, os.O_WRONLY, 0666)
	if err != nil {
		return
	}
	defer file.Close()
	_, err = file.Seek(int64(pos), io.SeekStart)
	if err != nil {
		return
	}
	_, _ = file.WriteString(val)
}
var ErrNoLogsFound = errors.New("no log entries found in the specified range")
func ExtractLog(inputFileName string, start, end time.Time) ([]string, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var result []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) < 10 {
			continue
		}
		t, err := time.Parse("02.01.2006", line[:10])
		if err != nil {
			continue
		}
		if !t.Before(start) && !t.After(end) {
			result = append(result, line)
		}
	}
	if len(result) == 0 {
		return nil, ErrNoLogsFound
	}
	return result, nil
}
