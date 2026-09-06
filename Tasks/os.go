package main

import (
	"bufio"
	"os"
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
	fo, err := os.OpenFile(outFileName, os.O_APPEND | os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer fo.Close()
	scanner := bufio.NewScanner(fi)
	fi.Seek(int64(startpos), 0)
	for scanner.Scan() {
		_, err := fo.WriteString(scanner.Text())
		if err != nil {
			return err
		}
	}
	return nil
}