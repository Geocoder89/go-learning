package filemanager

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"time"
)


type FileManager struct {
	InputFilePath string
	OutPutFilePath string
}



func(fm FileManager) Readlines ()([]string, error) {
	file, err := os.Open(fm.InputFilePath)

	if err != nil {
		return nil, errors.New("Failed to Open file")
	}

	scannedValue := bufio.NewScanner(file)

	var lines []string
	for scannedValue.Scan() {
		lines = append(lines, scannedValue.Text())
	}
	err = scannedValue.Err()

	if err != nil {
	
		file.Close()
		return nil, errors.New("Failed to read line in file")
	}

	file.Close()
	return lines,nil
}

func (fm FileManager) WriteResult(data any ) error {
	file, err := os.Create(fm.OutPutFilePath)

	if err != nil {
		return errors.New("Failed to create file")
	}

	time.Sleep(3 * time.Second)

	encoder:= json.NewEncoder(file)

	err = encoder.Encode(data)
	if err != nil {
		file.Close()
		return errors.New("Failed to convert data to JSON")
	}

	file.Close()

	return nil

}

func New(inputPath, outputPath string) *FileManager {
	return &FileManager {
		InputFilePath: inputPath,
		OutPutFilePath: outputPath,
	}
}