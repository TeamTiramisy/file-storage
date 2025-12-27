package handler

import (
	"bytes"
	"file-storage-service/internal/model"
	"file-storage-service/internal/response"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/bytedance/gopkg/util/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const maxUploadSize = 5 << 20

var (
	imageTypes = map[string]interface{}{
		"image/jpeg": nil,
		"image/png":  nil,
	}
)

// @Summary Upload Image
// @Security ApiKeyAuth
// @Tags files
// @Description Upload image
// @ModuleID adminUploadImage
// @Accept mpfd
// @Produce json
// @Param file formData file true "file"
// @Success 200 {string} string "token"
// @Failure 400,404 {object} response.errorResponse
// @Failure 500 {object} response.errorResponse
// @Failure default {object} response.errorResponse
// @Router /files/upload/image [post]
func (h *Handler) adminUploadImage(c *gin.Context) {
	id, err := getUserId(c)
	if err != nil {
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize)

	file, fileHeader, err := c.Request.FormFile("file")
	if err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	defer file.Close()

	buffer := make([]byte, fileHeader.Size)

	if _, err := file.Read(buffer); err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	contentType := http.DetectContentType(buffer)

	if _, ex := imageTypes[contentType]; !ex {
		response.NewErrorResponse(c, http.StatusBadRequest, "file type is not supported")
		return
	}

	tempFilename := fmt.Sprintf("%s-%s", uuid.New().String(), fileHeader.Filename)

	f, err := os.OpenFile(tempFilename, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0o666)
	if err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, "failed to create temp file")

		return
	}

	defer func() {
		f.Close()
		removeFile(tempFilename)
	}()

	if _, err := io.Copy(f, bytes.NewReader(buffer)); err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, "failed to write chunk to temp file")

		return
	}

	url, err := h.services.Files.UploadAndSaveFile(c.Request.Context(), model.File{
		UserId:      id,
		ContentType: contentType,
		Filename:    tempFilename,
		Size:        fileHeader.Size,
	})

	if err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error())

		return
	}

	c.JSON(http.StatusOK, &response.UploadResponse{URL: url})
}

// @Summary Get Files
// @Security ApiKeyAuth
// @Tags files
// @Description Get files
// @ModuleID getAllNews
// @Accept json
// @Produce json
// @Success 200 {object} []model.File
// @Failure 400,404 {object} response.errorResponse
// @Failure 500 {object} response.errorResponse
// @Failure default {object} response.errorResponse
// @Router /files/all [get]
func (h *Handler) getAll(c *gin.Context) {
	files, err := h.services.Files.GetAll()
	if err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, files)
}

// @Summary Delete File By Id
// @Security ApiKeyAuth
// @Tags files
// @Description Delete file by id
// @ModuleID deleteFile
// @Accept  json
// @Produce  json
// @Param id path int true "File ID"
// @Success 200 {object} map[string]string
// @Failure 400,404 {object} response.errorResponse
// @Failure 500 {object} response.errorResponse
// @Failure default {object} response.errorResponse
// @Router /files/{id} [delete]
func (h *Handler) deleteFile(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.NewErrorResponse(c, http.StatusBadRequest, "invalid id")
		return
	}

	err = h.services.Files.Delete(c.Request.Context(), id)
	if err != nil {
		response.NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func removeFile(filename string) {
	if err := os.Remove(filename); err != nil {
		logger.Error("removeFile(): ", err)
	}
}
