package postgres

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"pomojka/config"
	"pomojka/model"

	_ "github.com/lib/pq"
)

type Storage struct {
	db  *sql.DB
	log *slog.Logger
}

type FileState struct {
	Path  string
	MTime time.Time
	Size  int64
}

func buildPostgresConnStr(cfg *config.Config) string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DbUser, cfg.DbPassword),
		Host:   cfg.DbHost + ":5432",
		Path:   cfg.DbName,
	}
	q := u.Query()
	q.Set("sslmode", "disable")
	u.RawQuery = q.Encode()

	return u.String()
}

func New(cfg *config.Config, logger *slog.Logger) (*Storage, error) {
	db, err := sql.Open("postgres", buildPostgresConnStr(cfg))
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	storage := &Storage{db: db, log: logger}

	if err := storage.RunMigrations(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrations failed: %w", err)
	}

	return storage, nil
}

func (p *Storage) Save(files []model.FileMeta) error {
	if len(files) == 0 {
		p.log.Warn("No files to save")
		return nil
	}

	tx, err := p.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	
	stmt, err := tx.Prepare(`
        INSERT INTO files (path, name, size, mtime, is_dir, volume_id, file_id, metadata, created_at) 
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
        ON CONFLICT (file_id) WHERE file_id IS NOT NULL DO UPDATE
        SET name = EXCLUDED.name,
            path = EXCLUDED.path,
            size = EXCLUDED.size,
            mtime = EXCLUDED.mtime,
            is_dir = EXCLUDED.is_dir,
            volume_id = EXCLUDED.volume_id,
			metadata = EXCLUDED.metadata,
			updated_at = NOW()
    `)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, f := range files {
		var metadataJSON interface{}
		if f.Metadata != nil {
			metadataJSON, err = json.Marshal(f.Metadata)
			if err != nil {
				p.log.Error("Failed to marshal metadata", "path", f.Path, "error", err)
				metadataJSON = nil
			}
		} else {
			metadataJSON = nil
		}

		_, err := stmt.Exec(f.Path, f.Name, f.Size, f.MTime.UTC(), f.IsDir, f.VolumeID, f.FileID, metadataJSON)

		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (p *Storage) GetAllFileRecords() (map[uint64]FileState, error) {
	rows, err := p.db.Query(`
        SELECT file_id, path, mtime, size 
        FROM files
        WHERE file_id IS NOT NULL
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	states := make(map[uint64]FileState)
	for rows.Next() {
		var fileID uint64
		var state FileState
		if err := rows.Scan(&fileID, &state.Path, &state.MTime, &state.Size); err != nil {
			return nil, err
		}
		states[fileID] = state
	}
	return states, nil
}

func (p *Storage) FindFilesByMinSize(minSize int64) ([]model.FileMeta, error) {
	query := `
        SELECT path, name, size, mtime, is_dir, volume_id, file_id, metadata
        FROM files
        WHERE size >= $1
        ORDER BY size DESC
        LIMIT 1000
    `

	rows, err := p.db.Query(query, minSize)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []model.FileMeta
	for rows.Next() {
		var fileMeta model.FileMeta
		var metadataJSON []byte
		err := rows.Scan(
			&fileMeta.Path,
			&fileMeta.Name,
			&fileMeta.Size,
			&fileMeta.MTime,
			&fileMeta.IsDir,
			&fileMeta.VolumeID,
			&fileMeta.FileID,
			&metadataJSON,
		)
		if err != nil {
			return nil, err
		}

		if metadataJSON != nil {
			json.Unmarshal(metadataJSON, &fileMeta.Metadata)
		}

		files = append(files, fileMeta)
	}

	return files, rows.Err()
}

func (p *Storage) GetStats() (int64, error) {
	var count int64
	err := p.db.QueryRow("SELECT COUNT(*) FROM files").Scan(&count)
	return count, err
}

func (p *Storage) Close() error {
	return p.db.Close()
}
