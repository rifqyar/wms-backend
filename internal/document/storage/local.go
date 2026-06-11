package storage

import (
	"context"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type StoredFile struct {
	FileName string
	FilePath string
	MimeType string
	FileSize int64
}

type Storage interface {
	Save(ctx context.Context, tenantID uuid.UUID, fileName string, content []byte, mimeType string) (StoredFile, error)
}

type LocalStorage struct {
	root string
}

func NewLocalStorage(root string) *LocalStorage {
	if root == "" {
		root = "./storage/documents"
	}
	return &LocalStorage{root: root}
}

func (s *LocalStorage) Save(ctx context.Context, tenantID uuid.UUID, fileName string, content []byte, mimeType string) (StoredFile, error) {
	select {
	case <-ctx.Done():
		return StoredFile{}, ctx.Err()
	default:
	}

	dir := filepath.Join(s.root, tenantID.String())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return StoredFile{}, err
	}
	path := filepath.Join(dir, fileName)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return StoredFile{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return StoredFile{}, err
	}
	return StoredFile{FileName: fileName, FilePath: path, MimeType: mimeType, FileSize: info.Size()}, nil
}
