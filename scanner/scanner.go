package scanner

import (
	"os"
	"path/filepath"
	"pomojka/logger"
	"pomojka/storage/postgres"
	"time"

	"pomojka/model"
)

type Scanner struct {
	storage *postgres.Storage
}

func NewScanner(store *postgres.Storage) *Scanner {
	return &Scanner{storage: store}
}

func (s *Scanner) Scan(root string) ([]model.FileMeta, error) {
	log := logger.Get()

	var files []model.FileMeta

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		meta, err := s.processFile(path, info)
		if err != nil {
			log.Warn("Error processing file", "path", path, "error", err)
			return nil
		}
		files = append(files, *meta)

		return nil
	})

	return files, err
}

func (s *Scanner) processFile(path string, info os.FileInfo) (*model.FileMeta, error) {
	var volumeID uint64 = 0 // TODO
	var fileID uint64 = 0   // TODO

	metadata := model.FileMeta{
		Path:      path,
		Name:      info.Name(),
		Size:      info.Size(),
		MTime:     info.ModTime(),
		IsDir:     info.IsDir(),
		VolumeID:  volumeID,
		FileID:    fileID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if !info.IsDir() {
		// TODO: process file metadata
		metadata.Metadata = nil
	}

	return &metadata, nil
}
