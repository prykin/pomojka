package metadata

import (
	"os"
)

type GenericExtractor struct{}

func (g *GenericExtractor) Supports(ext string) bool {
	return true
}

func (g *GenericExtractor) Extract(file *os.File) (Metadata, error) {
	return Metadata{"parsed_by": "generic"}, nil
}
