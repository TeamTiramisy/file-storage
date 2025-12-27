package response

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type errorResponse struct {
	Message string `json:"message"`
}

func NewErrorResponse(c *gin.Context, code int, msg string) {
	logrus.Error(msg)
	c.AbortWithStatusJSON(code, errorResponse{msg})
}

type UploadResponse struct {
	URL string `json:"url"`
}
