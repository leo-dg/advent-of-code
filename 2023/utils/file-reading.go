package utils

import (
	"bufio"
	"bytes"
	"io"
	"os"
)

var lineEnd = []byte("\n")

func ReadAllLines(path string) []string {
	file, err := os.Open(path)
	PanicIfNotNil(err)

	defer file.Close()

	lineCount := countLines(file)
	lines := make([]string, lineCount)

	scanner := bufio.NewScanner(file)

	for i := 0; scanner.Scan(); i++ {
		lines[i] = scanner.Text()
	}

	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	return lines
}

// Counts the number of \n characters in a file. Assumes that files are terminated
// by a \n character.
// Source: hyr[.]mn/counting-flowers-on-the-wall
func countLines(file *os.File) int {
	buffer := make([]byte, 32*1024)
	lineEndings := 0

	// Read the file in 32kiB chunks.
	for {
		bytesRead, readErr := file.Read(buffer)

		if readErr != nil {
			if readErr != io.EOF {
				panic(readErr)
			}

			// Because we read through the file, reset the file offset.
			_, seekErr := file.Seek(0, io.SeekStart)
			PanicIfNotNil(seekErr)

			return lineEndings
		}

		// Read may not overwrite all bytes written to buffer so read up to bytesRead.
		chunk := buffer[:bytesRead]
		lineEndings += bytes.Count(chunk, lineEnd)
	}
}
