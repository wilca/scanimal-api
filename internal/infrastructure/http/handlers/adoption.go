package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/scanimal/api/internal/domain/adoption"
	mysqlrepo "github.com/scanimal/api/internal/infrastructure/persistence/mysql"
)

type AdoptionHandler struct {
	repo *mysqlrepo.AdoptionRepository
}

func NewAdoptionHandler(repo *mysqlrepo.AdoptionRepository) *AdoptionHandler {
	return &AdoptionHandler{repo: repo}
}

func (h *AdoptionHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	filter := adoption.ListFilter{Page: page, Limit: limit}
	result, err := h.repo.FindAll(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *AdoptionHandler) GetByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	a, err := h.repo.FindByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "not found"})
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *AdoptionHandler) Create(c *gin.Context) {
	var req adoption.AdoptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	req.RequestNumber = fmt.Sprintf("ADO-%d", time.Now().UnixMilli())
	req.Status = "pendiente"
	id, err := h.repo.Create(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	req.ID = id
	c.JSON(http.StatusCreated, req)
}
