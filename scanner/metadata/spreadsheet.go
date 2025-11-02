package metadata

import (
	"os"
	"path/filepath"
	"strings"
)

type SpreadsheetExtractor struct{}

func (s *SpreadsheetExtractor) Supports(file *os.File) bool {
	ext := strings.ToLower(filepath.Ext(file.Name()))
	return ext == ".xls" || ext == ".xlsx"
}

func (s *SpreadsheetExtractor) Extract(file *os.File) (Metadata, error) {
	ext := strings.ToLower(filepath.Ext(file.Name()))

	meta := Metadata{
		"file_type": "application/vnd.ms-excel",
	}

	if ext == ".xlsx" {
		meta["file_type"] = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		meta["format"] = "xlsx"

		// XLSX files are ZIP archives, we can detect this
		buffer := make([]byte, 4)
		file.Read(buffer)
		file.Seek(0, 0)

		if string(buffer) == "PK\x03\x04" {
			meta["is_valid"] = true
			meta["contains_data"] = true
		} else {
			meta["is_valid"] = false
		}

	} else if ext == ".xls" {
		meta["format"] = "xls"

		buffer := make([]byte, 8)
		file.Read(buffer)
		file.Seek(0, 0)

		// XLS files start with compound document signature
		if len(buffer) >= 8 && string(buffer[:8]) == "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1" {
			meta["is_valid"] = true
			meta["contains_data"] = true
		} else {
			meta["is_valid"] = false
		}
	}

	//TODO: XML parser for full info
	meta["estimated_sheets"] = "unknown"
	meta["estimated_rows"] = "unknown"
	meta["estimated_columns"] = "unknown"

	return meta, nil
}
