package entity

import (
	"database/sql/driver"
	"time"
)

// File represents the file entity for business logic
type File struct {
	ID           string    `json:"id"`
	Filename     string    `json:"filename"`
	OriginalName string    `json:"original_name"`
	Size         int64     `json:"size"`
	MimeType     string    `json:"mime_type"`
	Description  string    `json:"description,omitempty"`
	Category     string    `json:"category,omitempty"`
	UploadedAt   time.Time `json:"uploaded_at"`
}

// DBFile represents file table structure for database operations
type DBFile struct {
	ID           string    `db:"id"`
	Filename     string    `db:"filename"`
	OriginalName string    `db:"original_name"`
	Size         int64     `db:"size"`
	MimeType     string    `db:"mime_type"`
	Description  string    `db:"description"`
	Category     string    `db:"category"`
	UploadedAt   time.Time `db:"uploaded_at"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"`
}

// ToFile converts DBFile to business File entity
func (d *DBFile) ToFile() *File {
	return &File{
		ID:           d.ID,
		Filename:     d.Filename,
		OriginalName: d.OriginalName,
		Size:         d.Size,
		MimeType:     d.MimeType,
		Description:  d.Description,
		Category:     d.Category,
		UploadedAt:   d.UploadedAt,
	}
}

// FromFile converts business File entity to DBFile
func (d *DBFile) FromFile(f *File) {
	d.ID = f.ID
	d.Filename = f.Filename
	d.OriginalName = f.OriginalName
	d.Size = f.Size
	d.MimeType = f.MimeType
	d.Description = f.Description
	d.Category = f.Category
	d.UploadedAt = f.UploadedAt
	d.CreatedAt = time.Now()
	d.UpdatedAt = time.Now()
}

// Scan implements sql.Scanner interface for custom types if needed
func (f *File) Scan(value interface{}) error {
	// Implementation for scanning from database
	return nil
}

// Value implements driver.Valuer interface for custom types if needed
func (f File) Value() (driver.Value, error) {
	// Implementation for storing to database
	return nil, nil
}

// ExternalAPIFile represents file data from external API calls
type ExternalAPIFile struct {
	FileID      string            `json:"file_id"`
	Name        string            `json:"name"`
	ContentType string            `json:"content_type"`
	SizeBytes   int64             `json:"size_bytes"`
	Metadata    map[string]string `json:"metadata"`
	CreatedDate string            `json:"created_date"`
}

// ToFile converts external API response to business File entity
func (e *ExternalAPIFile) ToFile() (*File, error) {
	uploadedAt, err := time.Parse(time.RFC3339, e.CreatedDate)
	if err != nil {
		uploadedAt = time.Now()
	}

	return &File{
		ID:           e.FileID,
		Filename:     e.Name,
		OriginalName: e.Name,
		Size:         e.SizeBytes,
		MimeType:     e.ContentType,
		Description:  e.Metadata["description"],
		Category:     e.Metadata["category"],
		UploadedAt:   uploadedAt,
	}, nil
}

// CloudStorageFile represents file data for cloud storage operations (AWS S3, GCP, etc.)
type CloudStorageFile struct {
	Key          string            `json:"key"`
	Bucket       string            `json:"bucket"`
	ContentType  string            `json:"content_type"`
	Size         int64             `json:"size"`
	ETag         string            `json:"etag"`
	LastModified time.Time         `json:"last_modified"`
	Metadata     map[string]string `json:"metadata"`
}

// ToFile converts cloud storage data to business File entity
func (c *CloudStorageFile) ToFile() *File {
	return &File{
		ID:           c.Key,
		Filename:     c.Key,
		OriginalName: c.Metadata["original_name"],
		Size:         c.Size,
		MimeType:     c.ContentType,
		Description:  c.Metadata["description"],
		Category:     c.Metadata["category"],
		UploadedAt:   c.LastModified,
	}
}
