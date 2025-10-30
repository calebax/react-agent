package server

import (
	"react-xlsx/internal/handlers"

	"github.com/gin-gonic/gin"
)

// NewRouter sets up routes and returns a configured Gin engine.
func NewRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	// Health check
	r.GET("/healthz", handlers.Health)

	return r
}
