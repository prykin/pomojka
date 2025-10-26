package metadata

import (
	"os"
)

type MetadataExtractor interface {
	Supports(file *os.File) bool
	Extract(file *os.File) (Metadata, error)
}

type Metadata map[string]interface{}
