package handler

import (
	"file-storage-service/internal/service"

	_ "file-storage-service/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Handler struct {
	services *service.Service
}

func NewHandler(services *service.Service) *Handler {
	return &Handler{
		services: services,
	}
}

func (h *Handler) InitRouts() *gin.Engine {
	router := gin.New()

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	auth := router.Group("/auth")
	{
		auth.POST("/sign-up", h.signUp)
		auth.POST("/sign-in", h.signIn)
	}

	files := router.Group("/files", h.userIdentity)
	{
		files.POST("/upload/image", h.adminUploadImage)
		files.GET("/all", h.getAll)
		files.DELETE("/:id", h.roleMiddleware("ADMIN"), h.deleteFile)
	}

	return router
}
