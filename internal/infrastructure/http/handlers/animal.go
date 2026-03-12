package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/scanimal/api/internal/domain/animal"
	mysqlrepo "github.com/scanimal/api/internal/infrastructure/persistence/mysql"
)

type AnimalHandler struct {
	repo *mysqlrepo.AnimalRepository
}

func NewAnimalHandler(repo *mysqlrepo.AnimalRepository) *AnimalHandler {
	return &AnimalHandler{repo: repo}
}

func (h *AnimalHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	filter := animal.ListFilter{
		Nombre:    c.Query("nombre"),
		Categoria: c.Query("categoria"),
		Edad:      c.Query("edad"),
		Page:      page,
		Limit:     limit,
	}
	result, err := h.repo.FindAll(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *AnimalHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}
	a, err := h.repo.FindByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "not found"})
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *AnimalHandler) Create(c *gin.Context) {
	var a animal.Animal
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	id, err := h.repo.Create(c.Request.Context(), &a)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if len(a.Vaccines) > 0 {
		h.repo.SaveVaccines(c.Request.Context(), id, a.Vaccines)
	}
	a.ID = id
	c.JSON(http.StatusCreated, a)
}

func (h *AnimalHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}
	var a animal.Animal
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	a.ID = id
	if err := h.repo.Update(c.Request.Context(), &a); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	h.repo.DeleteVaccines(c.Request.Context(), id)
	if len(a.Vaccines) > 0 {
		h.repo.SaveVaccines(c.Request.Context(), id, a.Vaccines)
	}
	c.JSON(http.StatusOK, a)
}

func (h *AnimalHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}
	if err := h.repo.SoftDelete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
