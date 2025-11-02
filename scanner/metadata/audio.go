package metadata

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
)

type MP3Extractor struct{}

func (m *MP3Extractor) Supports(file *os.File) bool {
	return strings.ToLower(filepath.Ext(file.Name())) == ".mp3"
}

func (m *MP3Extractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "audio/mpeg",
		"format":    "MP3",
	}

	buffer := make([]byte, 1024)
	n, err := file.Read(buffer)
	if err != nil && n == 0 {
		return meta, err
	}

	// Check for ID3v2 tag at the beginning
	hasID3v2 := n >= 10 && string(buffer[:3]) == "ID3"
	meta["has_id3v2"] = hasID3v2

	// Look for MP3 frame sync (11 bits set to 1)
	for i := 0; i < n-4; i++ {
		if (buffer[i] == 0xFF) && ((buffer[i+1] & 0xE0) == 0xE0) {
			header := binary.BigEndian.Uint32(buffer[i : i+4])

			// Extract MPEG version
			version := (header >> 19) & 0x3
			var mpegVersion string
			switch version {
			case 0:
				mpegVersion = "2.5"
			case 2:
				mpegVersion = "2"
			case 3:
				mpegVersion = "1"
			}
			meta["mpeg_version"] = mpegVersion

			// Extract layer
			layer := (header >> 17) & 0x3
			var layerDesc string
			switch layer {
			case 1:
				layerDesc = "III"
			case 2:
				layerDesc = "II"
			case 3:
				layerDesc = "I"
			}
			meta["layer"] = layerDesc

			// Extract bitrate
			bitrateIndex := (header >> 12) & 0xF
			bitrates := []int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}
			if int(bitrateIndex) < len(bitrates) {
				meta["bitrate"] = bitrates[bitrateIndex]
			}

			// Extract sample rate
			sampleRateIndex := (header >> 10) & 0x3
			sampleRates := []int{44100, 48000, 32000}
			if int(sampleRateIndex) < len(sampleRates) {
				meta["sample_rate"] = sampleRates[sampleRateIndex]
			}

			break
		}
	}

	//TODO: use ffmpeg for media metadata
	meta["has_variable_bitrate"] = "unknown"
	meta["duration"] = "unknown"

	return meta, nil
}

type WAVExtractor struct{}

func (w *WAVExtractor) Supports(file *os.File) bool {
	buffer := make([]byte, 12)
	file.Read(buffer)
	file.Seek(0, 0)
	return len(buffer) >= 12 && string(buffer[:4]) == "RIFF" && string(buffer[8:12]) == "WAVE"
}

func (w *WAVExtractor) Extract(file *os.File) (Metadata, error) {
	meta := Metadata{
		"file_type": "audio/wav",
		"format":    "WAV",
	}

	buffer := make([]byte, 44)
	n, err := file.Read(buffer)
	if err != nil && n < 44 {
		return meta, err
	}

	if n >= 12 && string(buffer[:4]) == "RIFF" && string(buffer[8:12]) == "WAVE" {
		meta["is_valid"] = true

		// Extract format info from fmt chunk
		if string(buffer[12:16]) == "fmt " {
			audioFormat := binary.LittleEndian.Uint16(buffer[20:22])
			meta["audio_format"] = int(audioFormat)

			channels := binary.LittleEndian.Uint16(buffer[22:24])
			meta["channels"] = int(channels)

			sampleRate := binary.LittleEndian.Uint32(buffer[24:28])
			meta["sample_rate"] = int(sampleRate)

			byteRate := binary.LittleEndian.Uint32(buffer[28:32])
			meta["byte_rate"] = int(byteRate)

			blockAlign := binary.LittleEndian.Uint16(buffer[32:34])
			meta["block_align"] = int(blockAlign)

			bitsPerSample := binary.LittleEndian.Uint16(buffer[34:36])
			meta["bits_per_sample"] = int(bitsPerSample)
		}

		// File size
		fileSize := binary.LittleEndian.Uint32(buffer[4:8])
		meta["file_size"] = int(fileSize)

	} else {
		meta["is_valid"] = false
	}

	//TODO: use ffmpeg for media metadata
	meta["duration"] = "unknown"

	return meta, nil
}
