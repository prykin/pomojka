package model

import "time"

type FileMeta struct {
	Path      string                 `json:"path"`
	Name      string                 `json:"name"`
	Size      int64                  `json:"size"`
	MTime     time.Time              `json:"mtime"`
	IsDir     bool                   `json:"is_dir"`
	VolumeID  uint64                 `json:"volume_id,omitempty"`
	FileID    uint64                 `json:"file_id,omitempty"`
	FileType  string                 `json:"file_type,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}
