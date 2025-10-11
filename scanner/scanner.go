package scanner

import (
	"log/slog"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"pomojka/model"
	"pomojka/scanner/fsid"
	"pomojka/scanner/metadata"
	"pomojka/storage/postgres"
)

type Scanner struct {
	storage *postgres.Storage
	log     *slog.Logger
}

func NewScanner(store *postgres.Storage, logger *slog.Logger) *Scanner {
	return &Scanner{storage: store, log: logger}
}

func (s *Scanner) Scan(root string) ([]model.FileMeta, error) {
	var files []model.FileMeta
	var seenFileIds = make(map[uint64]bool)

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return nil
		}

		if stat, ok := info.Sys().(*syscall.Stat_t); ok {
			inode := stat.Ino
			if seenFileIds[inode] {
				s.log.Debug("Skip duplicate hard link", "path", path)
				return nil
			}
			seenFileIds[inode] = true
		}

		meta, err := s.processFile(path, info)
		if err != nil {
			s.log.Warn("Error processing file", "path", path, "error", err)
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
