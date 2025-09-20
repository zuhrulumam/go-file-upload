package domain

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/zuhrulumam/go-file-upload/business/entity"
)

type FileStorageDomainInterface interface {
	SaveFile(ctx context.Context, file *entity.File, fileHeader *multipart.FileHeader) error
	StoreMetadata(ctx context.Context, file *entity.File) error
	GetMetadata(ctx context.Context, id string) (*entity.File, error)
	ListFiles(ctx context.Context, offset, limit int, category string) ([]*entity.File, int64, error)
	DeleteFile(ctx context.Context, id string) error
	GetFilePath(ctx context.Context, id string) (string, error)
}

type FileStorageDomain struct {
	uploadDir string
	metadata  map[string]*entity.File
	mu        sync.RWMutex
}

func NewFileStorageDomain(uploadDir string) FileStorageDomainInterface {
	// Create upload directory if it doesn't exist
	os.MkdirAll(uploadDir, 0755)

	domain := &FileStorageDomain{
		uploadDir: uploadDir,
		metadata:  make(map[string]*entity.File),
	}

	// Load existing metadata if available
	domain.loadMetadata()

	return domain
}

func (d *FileStorageDomain) SaveFile(ctx context.Context, file *entity.File, fileHeader *multipart.FileHeader) error {
	src, err := fileHeader.Open()
	if err != nil {
		return fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	filePath := filepath.Join(d.uploadDir, file.Filename)
	dst, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

func (d *FileStorageDomain) StoreMetadata(ctx context.Context, file *entity.File) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.metadata[file.ID] = file

	// Persist metadata to file
	return d.saveMetadataToFile()
}

func (d *FileStorageDomain) GetMetadata(ctx context.Context, id string) (*entity.File, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	file, exists := d.metadata[id]
	if !exists {
		return nil, fmt.Errorf("file not found")
	}

	return file, nil
}

func (d *FileStorageDomain) ListFiles(ctx context.Context, offset, limit int, category string) ([]*entity.File, int64, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var files []*entity.File
	var total int64

	for _, file := range d.metadata {
		if category != "" && !strings.EqualFold(file.Category, category) {
			continue
		}
		files = append(files, file)
		total++
	}

	// Simple pagination
	start := offset
	end := offset + limit

	if start >= len(files) {
		return []*entity.File{}, total, nil
	}

	if end > len(files) {
		end = len(files)
	}

	return files[start:end], total, nil
}

func (d *FileStorageDomain) DeleteFile(ctx context.Context, id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	file, exists := d.metadata[id]
	if !exists {
		return fmt.Errorf("file not found")
	}

	// Delete physical file
	filePath := filepath.Join(d.uploadDir, file.Filename)
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete physical file: %w", err)
	}

	// Remove from metadata
	delete(d.metadata, id)

	// Persist metadata changes
	return d.saveMetadataToFile()
}

func (d *FileStorageDomain) GetFilePath(ctx context.Context, id string) (string, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	file, exists := d.metadata[id]
	if !exists {
		return "", fmt.Errorf("file not found")
	}

	filePath := filepath.Join(d.uploadDir, file.Filename)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return "", fmt.Errorf("physical file not found")
	}

	return filePath, nil
}

// Private methods for metadata persistence
func (d *FileStorageDomain) saveMetadataToFile() error {
	metadataPath := filepath.Join(d.uploadDir, "metadata.json")

	// Convert to DB format for persistence
	dbFiles := make(map[string]*entity.DBFile)
	for id, file := range d.metadata {
		dbFile := &entity.DBFile{}
		dbFile.FromFile(file)
		dbFiles[id] = dbFile
	}

	data, err := json.Marshal(dbFiles)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	if err := os.WriteFile(metadataPath, data, 0644); err != nil {
		return fmt.Errorf("failed to save metadata file: %w", err)
	}

	return nil
}

func (d *FileStorageDomain) loadMetadata() {
	metadataPath := filepath.Join(d.uploadDir, "metadata.json")

	data, err := os.ReadFile(metadataPath)
	if err != nil {
		// File doesn't exist, start with empty metadata
		return
	}

	var dbFiles map[string]*entity.DBFile
	if err := json.Unmarshal(data, &dbFiles); err != nil {
		// Invalid JSON, start with empty metadata
		return
	}

	// Convert from DB format to business entities
	for id, dbFile := range dbFiles {
		d.metadata[id] = dbFile.ToFile()
	}
}
