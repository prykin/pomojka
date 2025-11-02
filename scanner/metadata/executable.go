package metadata

import (
	"encoding/binary"
	"os"
)

type ExecutableExtractor struct{}

func (e *ExecutableExtractor) Supports(file *os.File) bool {
	buffer := make([]byte, 2)
	file.Read(buffer)
	file.Seek(0, 0)
	return len(buffer) >= 2 && string(buffer) == "MZ"
}

func (e *ExecutableExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "application/x-msdownload",
		"format":    "EXE",
	}

	buffer := make([]byte, 64)
	n, err := file.Read(buffer)
	if err != nil && n < 64 {
		return meta, err
	}

	if n >= 2 && string(buffer[:2]) == "MZ" {
		meta["is_valid"] = true

		if n >= 60 {
			peOffset := binary.LittleEndian.Uint32(buffer[60:64])
			meta["pe_offset"] = int(peOffset)

			if int(peOffset) < n && n >= int(peOffset)+24 {
				peHeader := buffer[peOffset:]

				if len(peHeader) >= 24 && string(peHeader[:4]) == "PE\x00\x00" {
					meta["has_pe_header"] = true

					machine := binary.LittleEndian.Uint16(peHeader[4:6])
					switch machine {
					case 0x014c:
						meta["architecture"] = "x86"
					case 0x0200:
						meta["architecture"] = "Intel Itanium"
					case 0x8664:
						meta["architecture"] = "x64"
					case 0x01c4:
						meta["architecture"] = "ARM64"
					default:
						meta["architecture"] = "unknown"
					}

					sections := binary.LittleEndian.Uint16(peHeader[6:8])
					meta["section_count"] = int(sections)

				} else {
					meta["has_pe_header"] = false
				}
			}
		}

	} else {
		meta["is_valid"] = false
	}

	//TODO: use library of 'file' command to extract metadata from binaries
	meta["is_gui_app"] = "unknown"
	meta["is_console_app"] = "unknown"
	meta["has_debug_info"] = "unknown"

	return meta, nil
}
