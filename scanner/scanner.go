package scanner

import (
	"os"
	"path/filepath"
	"time"

	"pomojka/logger"
	"pomojka/model"
	"pomojka/scanner/fsid"
	"pomojka/scanner/metadata"
	"pomojka/storage/postgres"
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
	fileID, err := fsid.GetFileID(path)
	if err != nil {
		// TODO: fallback, path as id
		return nil, err
	}

	fileMeta := model.FileMeta{
		Path:      path,
		Name:      info.Name(),
		Size:      info.Size(),
		MTime:     info.ModTime().UTC().Truncate(time.Microsecond),
		IsDir:     info.IsDir(),
		VolumeID:  fileID.VolumeID,
		FileID:    fileID.FileID,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	if !info.IsDir() {
		if meta, err := metadata.ExtractMetadata(path); err == nil {
			fileMeta.Metadata = meta
		}
	}

	return &fileMeta, nil
}
