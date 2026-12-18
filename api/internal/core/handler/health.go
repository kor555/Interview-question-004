package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HttpHealthHandler struct {
}

func NewHealthHandler() *HttpHealthHandler {
	return &HttpHealthHandler{}
}

func (h *HttpHealthHandler) Healthcheck(c *gin.Context) {
	c.JSON(http.StatusOK, "Healthy")
}

func (h *HttpHealthHandler) Version(c *gin.Context) {
	version := "0.0.1"
	buildDate := "2026-12-17" //time.Now().Format("2006-01-02")

	response := map[string]interface{}{
		"version":   version,
		"buildDate": buildDate,
		"status":    "ok",
	}

	c.JSON(http.StatusOK, response)
}
