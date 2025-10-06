package scanner

import (
	"os"
	"path/filepath"
	"time"

	"pomojka/model"
)

func Scan(root string) ([]model.FileMeta, error) {
	var files []model.FileMeta

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		files = append(files, model.FileMeta{
			Path:      path,
			Name:      info.Name(),
			Size:      info.Size(),
			MTime:     info.ModTime(),
			IsDir:     info.IsDir(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		})

		return nil
	})

	return files, err
}
