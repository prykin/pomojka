package fsid

import (
	"syscall"
)

type FileID struct {
	VolumeID uint64 // 0 - unknown
	FileID   uint64
}

func GetFileID(path string) (*FileID, error) {
	// TODO: add support for windows
	var stat syscall.Stat_t
	if err := syscall.Stat(path, &stat); err != nil {
		return nil, err
	}
	return &FileID{
		VolumeID: uint64(stat.Dev),
		FileID:   stat.Ino,
	}, nil
}
