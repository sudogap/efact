package http

import (
	"ms1/internal/infrastructure/http/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(documentHandler *handlers.DocumentHandler) *gin.Engine {
	router := gin.Default()
	
	documents := router.Group("/documents")
	{
		documents.POST("", documentHandler.Create)
		documents.GET("", documentHandler.List)
		documents.GET("/:id", documentHandler.Get)
		documents.PUT("/:id", documentHandler.Update)
		documents.DELETE("/:id", documentHandler.Delete)
		documents.POST("/verify", documentHandler.Verify)
	}
	
	return router
}
