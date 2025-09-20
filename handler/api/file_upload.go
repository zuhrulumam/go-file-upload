package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zuhrulumam/go-file-upload/business/usecase"
	"github.com/zuhrulumam/go-file-upload/handler/api/request"
	"github.com/zuhrulumam/go-file-upload/handler/api/response"
)

type FileHandler struct {
	fileUsecase usecase.FileUsecaseInterface
}

func NewFileHandler(router *gin.Engine, fileUsecase usecase.FileUsecaseInterface) {
	handler := &FileHandler{
		fileUsecase: fileUsecase,
	}

	api := router.Group("/api/v1")
	{
		api.POST("/files/upload", handler.UploadFile)
		api.GET("/files/:id", handler.GetFile)
		api.GET("/files", handler.ListFiles)
		api.DELETE("/files/:id", handler.DeleteFile)
		api.GET("/files/:id/download", handler.DownloadFile)
	}
}

// UploadFile godoc
// @Summary Upload a file
// @Description Upload a file with optional description and category
// @Tags files
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "File to upload"
// @Param description formData string false "File description"
// @Param category formData string false "File category"
// @Success 201 {object} response.BaseResponse{data=response.FileResponse}
// @Failure 400 {object} response.BaseResponse
// @Failure 500 {object} response.BaseResponse
// @Router /api/v1/files/upload [post]
func (h *FileHandler) UploadFile(c *gin.Context) {
	var req request.UploadFileRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.BaseResponse{
			Success: false,
			Message: "Invalid request",
			Error:   err.Error(),
		})
		return
	}

	file, err := h.fileUsecase.UploadFile(c.Request.Context(), req.File, req.Description, req.Category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.BaseResponse{
			Success: false,
			Message: "Failed to upload file",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, response.BaseResponse{
		Success: true,
		Message: "File uploaded successfully",
		Data: response.FileResponse{
			ID:           file.ID,
			Filename:     file.Filename,
			OriginalName: file.OriginalName,
			Size:         file.Size,
			MimeType:     file.MimeType,
			Description:  file.Description,
			Category:     file.Category,
			UploadedAt:   file.UploadedAt,
			URL:          "/api/v1/files/" + file.ID,
		},
	})
}

// GetFile godoc
// @Summary Get file information
// @Description Get file metadata by ID
// @Tags files
// @Produce json
// @Param id path string true "File ID"
// @Success 200 {object} response.BaseResponse{data=response.FileResponse}
// @Failure 400 {object} response.BaseResponse
// @Failure 404 {object} response.BaseResponse
// @Router /api/v1/files/{id} [get]
func (h *FileHandler) GetFile(c *gin.Context) {
	var req request.GetFileRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.BaseResponse{
			Success: false,
			Message: "Invalid file ID",
			Error:   err.Error(),
		})
		return
	}

	file, err := h.fileUsecase.GetFile(c.Request.Context(), req.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.BaseResponse{
			Success: false,
			Message: "File not found",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.BaseResponse{
		Success: true,
		Message: "File retrieved successfully",
		Data: response.FileResponse{
			ID:           file.ID,
			Filename:     file.Filename,
			OriginalName: file.OriginalName,
			Size:         file.Size,
			MimeType:     file.MimeType,
			Description:  file.Description,
			Category:     file.Category,
			UploadedAt:   file.UploadedAt,
			URL:          "/api/v1/files/" + file.ID,
		},
	})
}

// ListFiles godoc
// @Summary List files
// @Description Get a paginated list of files with optional category filter
// @Tags files
// @Produce json
// @Param page query int false "Page number" minimum(1) default(1)
// @Param limit query int false "Items per page" minimum(1) maximum(100) default(10)
// @Param category query string false "Filter by category"
// @Success 200 {object} response.BaseResponse{data=response.ListFilesResponse}
// @Failure 400 {object} response.BaseResponse
// @Failure 500 {object} response.BaseResponse
// @Router /api/v1/files [get]
func (h *FileHandler) ListFiles(c *gin.Context) {
	var req request.ListFilesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.BaseResponse{
			Success: false,
			Message: "Invalid query parameters",
			Error:   err.Error(),
		})
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}
	if req.Limit == 0 {
		req.Limit = 10
	}

	files, total, err := h.fileUsecase.ListFiles(c.Request.Context(), req.Page, req.Limit, req.Category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.BaseResponse{
			Success: false,
			Message: "Failed to list files",
			Error:   err.Error(),
		})
		return
	}

	var fileResponses []response.FileResponse
	for _, file := range files {
		fileResponses = append(fileResponses, response.FileResponse{
			ID:           file.ID,
			Filename:     file.Filename,
			OriginalName: file.OriginalName,
			Size:         file.Size,
			MimeType:     file.MimeType,
			Description:  file.Description,
			Category:     file.Category,
			UploadedAt:   file.UploadedAt,
			URL:          "/api/v1/files/" + file.ID,
		})
	}

	totalPages := int(total) / req.Limit
	if int(total)%req.Limit > 0 {
		totalPages++
	}

	c.JSON(http.StatusOK, response.BaseResponse{
		Success: true,
		Message: "Files retrieved successfully",
		Data: response.ListFilesResponse{
			Files:      fileResponses,
			Total:      total,
			Page:       req.Page,
			Limit:      req.Limit,
			TotalPages: totalPages,
		},
	})
}

// DeleteFile godoc
// @Summary Delete a file
// @Description Delete a file by ID
// @Tags files
// @Produce json
// @Param id path string true "File ID"
// @Success 200 {object} response.BaseResponse
// @Failure 400 {object} response.BaseResponse
// @Failure 500 {object} response.BaseResponse
// @Router /api/v1/files/{id} [delete]
func (h *FileHandler) DeleteFile(c *gin.Context) {
	var req request.GetFileRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.BaseResponse{
			Success: false,
			Message: "Invalid file ID",
			Error:   err.Error(),
		})
		return
	}

	err := h.fileUsecase.DeleteFile(c.Request.Context(), req.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.BaseResponse{
			Success: false,
			Message: "Failed to delete file",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.BaseResponse{
		Success: true,
		Message: "File deleted successfully",
	})
}

// DownloadFile godoc
// @Summary Download a file
// @Description Download file content by ID
// @Tags files
// @Produce application/octet-stream
// @Param id path string true "File ID"
// @Success 200 {file} binary
// @Failure 400 {object} response.BaseResponse
// @Failure 404 {object} response.BaseResponse
// @Router /api/v1/files/{id}/download [get]
func (h *FileHandler) DownloadFile(c *gin.Context) {
	var req request.GetFileRequest
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.BaseResponse{
			Success: false,
			Message: "Invalid file ID",
			Error:   err.Error(),
		})
		return
	}

	filePath, filename, err := h.fileUsecase.GetFileForDownload(c.Request.Context(), req.ID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.BaseResponse{
			Success: false,
			Message: "File not found",
			Error:   err.Error(),
		})
		return
	}

	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.File(filePath)
}
