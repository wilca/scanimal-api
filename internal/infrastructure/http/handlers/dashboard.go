package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/scanimal/api/internal/infrastructure/http/middleware"
	jwtpkg "github.com/scanimal/api/pkg/jwt"
)

type DashboardHandler struct {
	db *sql.DB
}

func NewDashboardHandler(db *sql.DB) *DashboardHandler {
	return &DashboardHandler{db: db}
}

func (h *DashboardHandler) Get(c *gin.Context) {
	claims := c.MustGet(middleware.ClaimsKey).(*jwtpkg.Claims)
	ctx := c.Request.Context()

	result := gin.H{}

	switch claims.Role {
	case "usuario":
		var total, pending, approved int
		h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM adoption_requests WHERE email=? AND deleted_at IS NULL`, claims.Email).Scan(&total)
		h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM adoption_requests WHERE email=? AND status='pendiente' AND deleted_at IS NULL`, claims.Email).Scan(&pending)
		h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM adoption_requests WHERE email=? AND status='aprobada' AND deleted_at IS NULL`, claims.Email).Scan(&approved)
		result["myAdoptions"] = gin.H{"total": total, "pending": pending, "approved": approved}

	default: // animalista + admin
		var activeAnimals, controlsToday, pendingAdoptions, activeUsers int
		h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM animals WHERE is_active=1 AND deleted_at IS NULL`).Scan(&activeAnimals)
		h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM controls WHERE DATE(created_at)=CURDATE() AND deleted_at IS NULL`).Scan(&controlsToday)
		h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM adoption_requests WHERE status='pendiente' AND deleted_at IS NULL`).Scan(&pendingAdoptions)
		if claims.Role == "administrador" {
			h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE is_active=1 AND deleted_at IS NULL`).Scan(&activeUsers)
		}

		// Recent adoptions
		rows, _ := h.db.QueryContext(ctx, `
			SELECT ar.id, ar.requester_name, a.name, ar.status
			FROM adoption_requests ar
			JOIN animals a ON a.id = ar.animal_id
			WHERE ar.deleted_at IS NULL
			ORDER BY ar.created_at DESC LIMIT 5`)
		type adoption struct {
			ID            int    `json:"id"`
			RequesterName string `json:"requesterName"`
			AnimalName    string `json:"animalName"`
			Status        string `json:"status"`
		}
		var recentAdoptions []adoption
		if rows != nil {
			defer rows.Close()
			for rows.Next() {
				var a adoption
				rows.Scan(&a.ID, &a.RequesterName, &a.AnimalName, &a.Status)
				recentAdoptions = append(recentAdoptions, a)
			}
		}

		result["activeAnimals"] = activeAnimals
		result["controlsToday"] = controlsToday
		result["pendingAdoptions"] = pendingAdoptions
		result["activeUsers"] = activeUsers
		result["recentAdoptions"] = recentAdoptions
	}

	c.JSON(http.StatusOK, result)
}
