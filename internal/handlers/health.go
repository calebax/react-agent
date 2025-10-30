package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

// Health returns a simple status for liveness/readiness checks.
func Health(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}