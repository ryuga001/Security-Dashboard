package handlers

import (
	"net/http"

	"server/internal/models"
	"server/internal/services"

	"github.com/gin-gonic/gin"
)

type PolicyHandler struct {
	service *services.PolicyService
}

func NewPolicyHandler(s *services.PolicyService) *PolicyHandler {
	return &PolicyHandler{service: s}
}

// CREATE
func (h *PolicyHandler) CreatePolicy(c *gin.Context) {
	var p models.Policy

	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.CreatePolicy(p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "policy created"})
}

// GET ALL
func (h *PolicyHandler) GetPolicies(c *gin.Context) {

	policies, err := h.service.GetPolicies()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, policies)
}
