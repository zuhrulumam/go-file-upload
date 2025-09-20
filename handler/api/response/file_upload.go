package response

import "time"

type BaseResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

type FileResponse struct {
	ID           string    `json:"id"`
	Filename     string    `json:"filename"`
	OriginalName string    `json:"original_name"`
	Size         int64     `json:"size"`
	MimeType     string    `json:"mime_type"`
	Description  string    `json:"description,omitempty"`
	Category     string    `json:"category,omitempty"`
	UploadedAt   time.Time `json:"uploaded_at"`
	URL          string    `json:"url"`
}

type ListFilesResponse struct {
	Files      []FileResponse `json:"files"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int            `json:"total_pages"`
}
