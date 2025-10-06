package postgres

import (
	"fmt"
	"pomojka/logger"
)

type Migration struct {
	ID   int
	Name string
	Up   string
}

var migrations = []Migration{
	{
		ID:   1,
		Name: "create_files_table",
		Up: `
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
        `,
	},
	{
		ID:   2,
		Name: "add_file_identity_and_metadata",
		Up: `
            ALTER TABLE files 
            ADD COLUMN IF NOT EXISTS volume_id BIGINT,
            ADD COLUMN IF NOT EXISTS file_id BIGINT,
            ADD COLUMN IF NOT EXISTS metadata JSONB;
        `,
	},
	{
		ID:   3,
		Name: "add_file_id_index",
		Up: `
			CREATE UNIQUE INDEX idx_file_id ON files(file_id) WHERE file_id IS NOT NULL;
        `,
	},
}

func (p *Storage) RunMigrations() error {
	log := logger.Get()
	_, err := p.db.Exec(`
        CREATE TABLE IF NOT EXISTS schema_migrations (
            version INT PRIMARY KEY
        );
    `)
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	var currentVersion int
	err = p.db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&currentVersion)
	if err != nil {
		return fmt.Errorf("failed to get current version: %w", err)
	}

	actualVersion := 0
	for _, m := range migrations {
		actualVersion = m.ID
		if m.ID > currentVersion {
			log.Info("Applying migration", "migration_id", m.ID, "migration_name", m.Name)
			_, err := p.db.Exec(m.Up)
			if err != nil {
				return fmt.Errorf("migration %d failed: %w", m.ID, err)
			}
			_, err = p.db.Exec("INSERT INTO schema_migrations (version) VALUES ($1)", m.ID)
			if err != nil {
				return fmt.Errorf("failed to record migration %d: %w", m.ID, err)
			}
		}
	}

	log.Info("Migrations applied.", "actual_version", actualVersion)
	return nil
}
