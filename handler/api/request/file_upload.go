package request

import "mime/multipart"

type UploadFileRequest struct {
	File        *multipart.FileHeader `form:"file" binding:"required"`
	Description string                `form:"description,omitempty"`
	Category    string                `form:"category,omitempty"`
}

type GetFileRequest struct {
	ID string `uri:"id" binding:"required"`
}

type ListFilesRequest struct {
	Page     int    `form:"page,omitempty" binding:"min=1"`
	Limit    int    `form:"limit,omitempty" binding:"min=1,max=100"`
	Category string `form:"category,omitempty"`
}
