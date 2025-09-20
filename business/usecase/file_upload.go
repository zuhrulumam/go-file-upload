package usecase

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zuhrulumam/go-file-upload/business/domain"
	"github.com/zuhrulumam/go-file-upload/business/entity"
)

type FileUsecaseInterface interface {
	UploadFile(ctx context.Context, fileHeader *multipart.FileHeader, description, category string) (*entity.File, error)
	GetFile(ctx context.Context, id string) (*entity.File, error)
	ListFiles(ctx context.Context, page, limit int, category string) ([]*entity.File, int64, error)
	DeleteFile(ctx context.Context, id string) error
	GetFileForDownload(ctx context.Context, id string) (string, string, error)
}

type FileUsecase struct {
	fileStorageDomain domain.FileStorageDomainInterface
}

func NewFileUsecase(fileStorageDomain domain.FileStorageDomainInterface) FileUsecaseInterface {
	return &FileUsecase{
		fileStorageDomain: fileStorageDomain,
	}
}

func (uc *FileUsecase) UploadFile(ctx context.Context, fileHeader *multipart.FileHeader, description, category string) (*entity.File, error) {
	// Validate file
	if err := uc.validateFile(fileHeader); err != nil {
		return nil, err
	}

	// Generate unique filename
	fileID := uuid.New().String()
	ext := filepath.Ext(fileHeader.Filename)
	filename := fileID + ext

	// Create file entity
	file := &entity.File{
		ID:           fileID,
		Filename:     filename,
		OriginalName: fileHeader.Filename,
		Size:         fileHeader.Size,
		MimeType:     fileHeader.Header.Get("Content-Type"),
		Description:  description,
		Category:     category,
		UploadedAt:   time.Now(),
	}

	// Save file using domain service
	if err := uc.fileStorageDomain.SaveFile(ctx, file, fileHeader); err != nil {
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	// Store file metadata using domain service
	if err := uc.fileStorageDomain.StoreMetadata(ctx, file); err != nil {
		// If metadata storage fails, delete the saved file
		uc.fileStorageDomain.DeleteFile(ctx, file.ID)
		return nil, fmt.Errorf("failed to store metadata: %w", err)
	}

	return file, nil
}

func (uc *FileUsecase) GetFile(ctx context.Context, id string) (*entity.File, error) {
	file, err := uc.fileStorageDomain.GetMetadata(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}
	return file, nil
}

func (uc *FileUsecase) ListFiles(ctx context.Context, page, limit int, category string) ([]*entity.File, int64, error) {
	offset := (page - 1) * limit
	files, total, err := uc.fileStorageDomain.ListFiles(ctx, offset, limit, category)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list files: %w", err)
	}
	return files, total, nil
}

func (uc *FileUsecase) DeleteFile(ctx context.Context, id string) error {
	if err := uc.fileStorageDomain.DeleteFile(ctx, id); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

func (uc *FileUsecase) GetFileForDownload(ctx context.Context, id string) (string, string, error) {
	file, err := uc.fileStorageDomain.GetMetadata(ctx, id)
	if err != nil {
		return "", "", fmt.Errorf("file not found: %w", err)
	}

	filePath, err := uc.fileStorageDomain.GetFilePath(ctx, id)
	if err != nil {
		return "", "", fmt.Errorf("file path not found: %w", err)
	}

	return filePath, file.OriginalName, nil
}

func (uc *FileUsecase) validateFile(fileHeader *multipart.FileHeader) error {
	// Check file size (10MB limit)
	const maxFileSize = 10 << 20 // 10MB
	if fileHeader.Size > maxFileSize {
		return fmt.Errorf("file size exceeds limit of %d bytes", maxFileSize)
	}

	// Check file extension
	allowedExts := []string{".jpg", ".jpeg", ".png", ".gif", ".pdf", ".doc", ".docx", ".txt"}
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))

	for _, allowedExt := range allowedExts {
		if ext == allowedExt {
			return nil
		}
	}

	return fmt.Errorf("file type %s is not allowed", ext)
}
