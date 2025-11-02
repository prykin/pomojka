package metadata

import (
	"os"
)

type ZIPExtractor struct{}

func (z *ZIPExtractor) Supports(file *os.File) bool {
	buffer := make([]byte, 4)
	file.Read(buffer)
	file.Seek(0, 0)
	return len(buffer) >= 4 && buffer[0] == 0x50 && buffer[1] == 0x4B && buffer[2] == 0x03 && buffer[3] == 0x04
}

func (z *ZIPExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type":     "application/zip",
		"compression":   "deflate",
		"is_compressed": true,
	}

	buffer := make([]byte, 4)
	file.Read(buffer)
	file.Seek(0, 0)

	meta["is_valid"] = len(buffer) >= 4 && buffer[0] == 0x50 && buffer[1] == 0x4B && buffer[2] == 0x03 && buffer[3] == 0x04

	//TODO: add verbose parsing (use library?)
	meta["estimated_files"] = "unknown"
	meta["has_encryption"] = "unknown"

	return meta, nil
}

type RARExtractor struct{}

func (r *RARExtractor) Supports(file *os.File) bool {
	buffer := make([]byte, 7)
	file.Read(buffer)
	file.Seek(0, 0)
	return len(buffer) >= 7 && string(buffer[:4]) == "Rar!"
}

func (r *RARExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type":     "application/x-rar-compressed",
		"compression":   "rar",
		"is_compressed": true,
	}

	buffer := make([]byte, 7)
	file.Read(buffer)
	file.Seek(0, 0)

	meta["is_valid"] = len(buffer) >= 4 && buffer[0] == 0x52 && buffer[1] == 0x61 && buffer[2] == 0x72 && buffer[3] == 0x21

	if len(buffer) >= 7 {
		version := buffer[6]
		meta["rar_version"] = int(version)
		meta["is_rar5"] = version >= 5
	}

	//TODO: add verbose parsing (use library?)
	meta["estimated_files"] = "unknown"
	meta["has_encryption"] = "unknown"

	return meta, nil
}
