package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/scanimal/api/internal/domain/user"
	mysqlrepo "github.com/scanimal/api/internal/infrastructure/persistence/mysql"
	"github.com/scanimal/api/pkg/password"
)

type UserHandler struct {
	repo *mysqlrepo.UserRepository
}

func NewUserHandler(repo *mysqlrepo.UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}

func (h *UserHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	filter := user.ListFilter{Names: c.Query("nombres"), Role: c.Query("rol"), Page: page, Limit: limit}
	result, err := h.repo.FindAll(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *UserHandler) Create(c *gin.Context) {
	var u user.User
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	// Auto-generate password
	plain := password.Generate(16)
	hash, err := password.Hash(plain)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "password hash error"})
		return
	}
	u.PasswordHash = hash

	id, err := h.repo.Create(c.Request.Context(), &u)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "Duplicate entry") && strings.Contains(msg, "email") {
			c.JSON(http.StatusConflict, gin.H{"message": "Ya existe un usuario con ese correo electrónico"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": msg})
		return
	}
	u.ID = id
	// TODO: send password via email
	c.JSON(http.StatusCreated, gin.H{"user": u, "generated_password": plain})
}

func (h *UserHandler) Update(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var u user.User
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	u.ID = id
	if err := h.repo.Update(c.Request.Context(), &u); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, u)
}

func (h *UserHandler) Delete(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.repo.SoftDelete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *UserHandler) UpdateRole(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var body struct{ RoleID uint8 `json:"role_id"` }
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	if err := h.repo.UpdateRole(c.Request.Context(), id, body.RoleID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "role updated"})
}
