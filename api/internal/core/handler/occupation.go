package handler

import (
	"api/internal/core/domain"
	"api/internal/core/port"
	"api/internal/utils"
	"api/pkg/constant"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type HttpOccupationHandler struct {
	OccupationService port.OccupationService
}

func NewOccupationHandler(occupationService port.OccupationService) *HttpOccupationHandler {
	return &HttpOccupationHandler{
		OccupationService: occupationService,
	}
}

func (h *HttpOccupationHandler) CreateOccupation(c *gin.Context) {
	var occupation *domain.Occupation
	if err := c.ShouldBindJSON(&occupation); err != nil {
		logrus.Error("Happened error when mapping request from FE. Error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	err := h.OccupationService.CreateOccupation(occupation)
	if err != nil { // todo add error handling for duplicate occupation
		logrus.Error("Happened error when creating occupation. Error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.BuildResponse(constant.Success, occupation))
}

func (h *HttpOccupationHandler) GetAllOccupations(c *gin.Context) {
	occupations, err := h.OccupationService.GetAllOccupations()
	if err != nil {
		logrus.Error("Happened error when fetching occupations. Error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, utils.BuildResponse(constant.Success, occupations))
}
