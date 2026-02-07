package http

import (
	"github.com/gin-gonic/gin"
)

func SetupSwaggerRoutes(router *gin.Engine) {
	router.Static("/docs", "./docs")
}
