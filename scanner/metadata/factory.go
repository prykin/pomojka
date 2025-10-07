package metadata

import (
	"os"
	"path/filepath"
)

var extractorsList []MetadataExtractor

func init() {
	extractorsList = []MetadataExtractor{
		&GenericExtractor{},
	}
}

func ExtractMetadata(path string) (Metadata, error) {
	ext := filepath.Ext(path)
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	for _, e := range extractorsList {
		if e.Supports(ext) {
			return e.Extract(file)
		}
	}
	return nil, nil
}
