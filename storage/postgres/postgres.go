package postgres

import (
	"database/sql"
	"pomojka/logger"
	"pomojka/model"

	_ "github.com/lib/pq"
)

type Storage struct {
	db *sql.DB
}

func New(connStr string) (*Storage, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS files (
            id SERIAL PRIMARY KEY,
            path TEXT NOT NULL UNIQUE,
            name TEXT NOT NULL,
            size BIGINT,
            mtime TIMESTAMP,
            is_dir BOOLEAN,
            created_at TIMESTAMP DEFAULT NOW(),
            updated_at TIMESTAMP DEFAULT NOW()
        );
    `)
	if err != nil {
		return nil, err
	}

	return &Storage{db: db}, nil
}

func (p *Storage) Save(files []model.FileMeta) error {
	log := logger.Get()

	tx, err := p.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	log.Debug("Saving files to database", "count", len(files))

	stmt, err := tx.Prepare(`
        INSERT INTO files (path, name, size, mtime, is_dir, updated_at)
        VALUES ($1, $2, $3, $4, $5, NOW())
        ON CONFLICT (path) DO UPDATE
        SET name = EXCLUDED.name,
            size = EXCLUDED.size,
            mtime = EXCLUDED.mtime,
            is_dir = EXCLUDED.is_dir,
            updated_at = NOW()
    `)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, f := range files {
		_, err := stmt.Exec(f.Path, f.Name, f.Size, f.MTime, f.IsDir)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (p *Storage) GetStats() (int64, error) {
	var count int64
	err := p.db.QueryRow("SELECT COUNT(*) FROM files").Scan(&count)
	return count, err
}

func (p *Storage) Close() error {
	return p.db.Close()
}
