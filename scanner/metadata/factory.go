package metadata

import (
	"os"
)

var extractorsList []MetadataExtractor

func init() {
	extractorsList = []MetadataExtractor{
		&TextExtractor{},
		&DocxExtractor{},
		&SpreadsheetExtractor{},
		&PresentationExtractor{},
		&JPEGExtractor{},
		&PNGExtractor{},
		&GIFExtractor{},
		&SVGExtractor{},
		&BMPExtractor{},
		&TIFFExtractor{},
		&HTMLExtractor{},
		&CSSExtractor{},
		&JavaScriptExtractor{},
		&ZIPExtractor{},
		&RARExtractor{},
		&MP3Extractor{},
		&WAVExtractor{},
		&MP4Extractor{},
		&AVIExtractor{},
		&MOVExtractor{},
		&JSONExtractor{},
		&XMLExtractor{},
		&PythonExtractor{},
		&CPPExtractor{},
		&ExecutableExtractor{},
		&BatchExtractor{},
		&ShellExtractor{},
		&LogExtractor{},
		&GenericExtractor{}, // Fallback
	}
}

func ExtractMetadata(path string) (Metadata, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	for _, e := range extractorsList {
		// Reset file pointer to beginning for each extractor
		_, seekErr := file.Seek(0, 0)
		if seekErr != nil {
			continue
		}
		if e.Supports(file) {
			// Reset file pointer again before extraction
			_, seekErr := file.Seek(0, 0)
			if seekErr != nil {
				return nil, seekErr
			}
			return e.Extract(file)
		}
	}
	return nil, nil
}
