package metadata

import (
	"os"
	"path/filepath"
	"strings"
)

type PresentationExtractor struct{}

func (p *PresentationExtractor) Supports(file *os.File) bool {
	ext := strings.ToLower(filepath.Ext(file.Name()))
	return ext == ".ppt" || ext == ".pptx"
}

func (p *PresentationExtractor) Extract(file *os.File) (Metadata, error) {
	ext := strings.ToLower(filepath.Ext(file.Name()))

	meta := Metadata{
		"file_type": "application/vnd.ms-powerpoint",
	}

	if ext == ".pptx" {
		meta["file_type"] = "application/vnd.openxmlformats-officedocument.presentationml.presentation"
		meta["format"] = "pptx"

		// PPTX files are ZIP archives
		buffer := make([]byte, 4)
		file.Read(buffer)
		file.Seek(0, 0)

		if string(buffer) == "PK\x03\x04" {
			meta["is_valid"] = true
			meta["contains_slides"] = true
		} else {
			meta["is_valid"] = false
		}

	} else if ext == ".ppt" {
		meta["format"] = "ppt"

		buffer := make([]byte, 8)
		file.Read(buffer)
		file.Seek(0, 0)

		if len(buffer) >= 8 && string(buffer[:8]) == "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1" {
			meta["is_valid"] = true
			meta["contains_slides"] = true
		} else {
			meta["is_valid"] = false
		}
	}

	//TODO: XML parser for full info
	meta["estimated_slides"] = "unknown"
	meta["has_animations"] = "unknown"
	meta["has_audio"] = "unknown"

	return meta, nil
}
