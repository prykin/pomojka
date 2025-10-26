package metadata

import (
	"io"
	"net/http"
	"os"
)

type GenericExtractor struct{}

func (g *GenericExtractor) Supports(file *os.File) bool {
	return true
}

func (g *GenericExtractor) Extract(file *os.File) (Metadata, error) {
	buffer := make([]byte, 512)
	_, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return nil, err
	}

	_, err = file.Seek(0, 0)
	if err != nil {
		return nil, err
	}

	mimeType := http.DetectContentType(buffer)
	meta := Metadata{"file_type": mimeType}

	return meta, nil
}
