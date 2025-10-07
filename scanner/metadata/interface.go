package metadata

import (
	"os"
)

type MetadataExtractor interface {
	Supports(ext string) bool
	Extract(file *os.File) (Metadata, error)
}

type Metadata map[string]interface{}
