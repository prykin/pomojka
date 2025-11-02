package metadata

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
)

type MP4Extractor struct{}

func (m *MP4Extractor) Supports(file *os.File) bool {
	buffer := make([]byte, 12)
	file.Read(buffer)
	file.Seek(0, 0)
	return len(buffer) >= 12 && string(buffer[4:8]) == "ftyp"
}

func (m *MP4Extractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "video/mp4",
		"format":    "MP4",
	}

	buffer := make([]byte, 20)
	n, err := file.Read(buffer)
	if err != nil && n < 12 {
		return meta, err
	}

	if n >= 12 && string(buffer[4:8]) == "ftyp" {
		meta["is_valid"] = true

		// Extract major brand
		if n >= 12 {
			majorBrand := string(buffer[8:12])
			meta["major_brand"] = majorBrand
		}

		meta["is_quicktime"] = strings.Contains(string(buffer[:n]), "qt  ")
		meta["is_isom"] = strings.Contains(string(buffer[:n]), "isom")
	} else {
		meta["is_valid"] = false
	}

	//TODO: use ffmpeg for media metadata
	meta["duration"] = "unknown"
	meta["resolution"] = "unknown"
	meta["codec"] = "unknown"
	meta["has_audio"] = "unknown"
	meta["has_video"] = "unknown"

	return meta, nil
}

type AVIExtractor struct{}

func (a *AVIExtractor) Supports(file *os.File) bool {
	buffer := make([]byte, 12)
	file.Read(buffer)
	file.Seek(0, 0)
	return len(buffer) >= 12 && string(buffer[:4]) == "RIFF" && string(buffer[8:12]) == "AVI "
}

func (a *AVIExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "video/avi",
		"format":    "AVI",
	}

	buffer := make([]byte, 64)
	n, err := file.Read(buffer)
	if err != nil && n < 64 {
		return meta, err
	}

	if n >= 12 && string(buffer[:4]) == "RIFF" && string(buffer[8:12]) == "AVI " {
		meta["is_valid"] = true

		fileSize := binary.LittleEndian.Uint32(buffer[4:8])
		meta["file_size"] = int(fileSize)

		// Look for avi header
		for i := 12; i < n-8; i++ {
			if string(buffer[i:i+4]) == "avih" {
				if i+8 < n {
					headerSize := binary.LittleEndian.Uint32(buffer[i+4 : i+8])
					meta["header_size"] = int(headerSize)
				}
				break
			}
		}

	} else {
		meta["is_valid"] = false
	}

	//TODO: use ffmpeg for media metadata
	meta["duration"] = "unknown"
	meta["resolution"] = "unknown"
	meta["codec"] = "unknown"
	meta["has_audio"] = "unknown"
	meta["has_video"] = "unknown"

	return meta, nil
}

type MOVExtractor struct{}

func (m *MOVExtractor) Supports(file *os.File) bool {
	return strings.ToLower(filepath.Ext(file.Name())) == ".mov"
}

func (m *MOVExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "video/quicktime",
		"format":    "MOV",
	}

	buffer := make([]byte, 20)
	n, err := file.Read(buffer)
	if err != nil && n < 8 {
		return meta, err
	}

	if n >= 8 {
		size := binary.BigEndian.Uint32(buffer[:4])
		atomType := string(buffer[4:8])

		meta["first_atom"] = atomType
		meta["first_atom_size"] = int(size)

		if atomType == "moov" || atomType == "ftyp" {
			meta["is_valid"] = true
		} else {
			meta["is_valid"] = false
		}
	}

	//TODO: use ffmpeg for media metadata
	meta["duration"] = "unknown"
	meta["resolution"] = "unknown"
	meta["codec"] = "unknown"
	meta["has_audio"] = "unknown"
	meta["has_video"] = "unknown"

	return meta, nil
}
