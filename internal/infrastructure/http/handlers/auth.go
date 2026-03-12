package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/scanimal/api/internal/domain/user"
	"github.com/scanimal/api/internal/infrastructure/config"
	firebasepkg "github.com/scanimal/api/internal/infrastructure/firebase"
	"github.com/scanimal/api/internal/infrastructure/http/middleware"
	mysqlrepo "github.com/scanimal/api/internal/infrastructure/persistence/mysql"
	jwtpkg "github.com/scanimal/api/pkg/jwt"
	"github.com/scanimal/api/pkg/password"
)

type AuthHandler struct {
	repo     *mysqlrepo.UserRepository
	cfg      *config.Config
	firebase *firebasepkg.Client
}

func NewAuthHandler(repo *mysqlrepo.UserRepository, cfg *config.Config, fb *firebasepkg.Client) *AuthHandler {
	return &AuthHandler{repo: repo, cfg: cfg, firebase: fb}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	user, err := h.repo.FindByEmail(c.Request.Context(), req.Email)
	if err != nil || !password.Compare(user.PasswordHash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Credenciales incorrectas"})
		return
	}

	if !user.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"message": "Cuenta desactivada"})
		return
	}

	expiry, _ := time.ParseDuration(h.cfg.JWTExpiry)
	if expiry == 0 {
		expiry = 24 * time.Hour
	}

	token, err := jwtpkg.Generate(user.ID, user.Role, user.Email, h.cfg.JWTSecret, expiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "error generating token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  user,
	})
}

func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	if h.firebase == nil {
		c.JSON(http.StatusNotImplemented, gin.H{"message": "Google OAuth no configurado"})
		return
	}

	var req struct {
		IDToken string `json:"id_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	token, err := h.firebase.Auth.VerifyIDToken(c.Request.Context(), req.IDToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Token de Google inválido"})
		return
	}

	email, _ := token.Claims["email"].(string)
	name, _ := token.Claims["name"].(string)
	picture, _ := token.Claims["picture"].(string)

	if email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "El token no contiene email"})
		return
	}

	// Find existing user or create one with role "usuario" (id=1)
	u, err := h.repo.FindByEmail(c.Request.Context(), email)
	if err != nil {
		newUser := &user.User{
			Names:  name,
			Email:  email,
			Phone:  "-",
			RoleID: 1,
		}
		if picture != "" {
			newUser.PhotoURL = &picture
		}
		id, createErr := h.repo.Create(c.Request.Context(), newUser)
		if createErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Error al crear usuario"})
			return
		}
		u, _ = h.repo.FindByID(c.Request.Context(), id)
	}

	if !u.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"message": "Cuenta desactivada"})
		return
	}

	expiry, _ := time.ParseDuration(h.cfg.JWTExpiry)
	if expiry == 0 {
		expiry = 24 * time.Hour
	}

	jwtToken, err := jwtpkg.Generate(u.ID, u.Role, u.Email, h.cfg.JWTSecret, expiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "error generating token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": jwtToken, "user": u})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	// JWT is stateless; client drops token
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

func (h *AuthHandler) Me(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)
	user, err := h.repo.FindByID(c.Request.Context(), claims.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)
	user, err := h.repo.FindByID(c.Request.Context(), claims.UserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)
	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	if err := h.repo.UpdateProfile(c.Request.Context(), claims.UserID, body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	user, _ := h.repo.FindByID(c.Request.Context(), claims.UserID)
	c.JSON(http.StatusOK, user)
}
