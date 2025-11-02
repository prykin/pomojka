package metadata

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

type TextExtractor struct{}

func (t *TextExtractor) Supports(file *os.File) bool {
	return strings.ToLower(filepath.Ext(file.Name())) == ".txt"
}

func (t *TextExtractor) Extract(file *os.File) (Metadata, error) {
	scanner := bufio.NewScanner(file)

	var lines, words, characters int
	var hasNonASCII bool

	for scanner.Scan() {
		line := scanner.Text()
		lines++

		wordsInLine := strings.Fields(line)
		words += len(wordsInLine)

		characters += len(line)

		for _, r := range line {
			if r > 127 {
				hasNonASCII = true
				break
			}
		}
		if hasNonASCII {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	encoding := "ASCII"
	if hasNonASCII {
		encoding = "UTF-8" //TODO: use library or file with --mime-encoding flag
	}

	meta := Metadata{
		"file_type":  "text/plain",
		"encoding":   encoding,
		"line_count": lines,
		"word_count": words,
		"char_count": characters,
	}

	return meta, nil
}

type DocxExtractor struct{}

func (d *DocxExtractor) Supports(file *os.File) bool {
	return strings.ToLower(filepath.Ext(file.Name())) == ".docx"
}

func (d *DocxExtractor) Extract(file *os.File) (Metadata, error) {
	buffer := make([]byte, 4)
	_, err := file.Read(buffer)
	if err != nil {
		return nil, err
	}

	_, err = file.Seek(0, 0)
	if err != nil {
		return nil, err
	}

	// Simple .docx validation
	isDocx := len(buffer) >= 4 && buffer[0] == 0x50 && buffer[1] == 0x4B && buffer[2] == 0x03 && buffer[3] == 0x04

	meta := Metadata{
		"file_type": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"is_valid":  isDocx,
	}

	if isDocx {
		//TODO: XML parser for full info
		meta["contains_text"] = true
		meta["estimated_pages"] = "unknown"
	}

	return meta, nil
}
