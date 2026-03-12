package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/scanimal/api/internal/domain/control"
	mysqlrepo "github.com/scanimal/api/internal/infrastructure/persistence/mysql"
)

type ControlHandler struct {
	repo *mysqlrepo.ControlRepository
}

func NewControlHandler(repo *mysqlrepo.ControlRepository) *ControlHandler {
	return &ControlHandler{repo: repo}
}

func (h *ControlHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	filter := control.ListFilter{AnimalID: c.Query("animal_id"), Page: page, Limit: limit}
	result, err := h.repo.FindAll(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *ControlHandler) GetByID(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	ctrl, err := h.repo.FindByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "not found"})
		return
	}
	c.JSON(http.StatusOK, ctrl)
}

func (h *ControlHandler) Create(c *gin.Context) {
	var ctrl control.Control
	if err := c.ShouldBindJSON(&ctrl); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	id, err := h.repo.Create(c.Request.Context(), &ctrl)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	ctrl.ID = id
	c.JSON(http.StatusCreated, ctrl)
}

func (h *ControlHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.repo.SoftDelete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
