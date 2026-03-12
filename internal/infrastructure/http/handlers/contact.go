package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

type contactRequest struct {
	Name    string `json:"name"    binding:"required"`
	Email   string `json:"email"   binding:"required,email"`
	Message string `json:"message" binding:"required"`
}

func Contact(c *gin.Context) {
	discordWebhook := os.Getenv("DISCORD_WEBHOOK_URL")
	if discordWebhook == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Servicio de contacto no configurado"})
		return
	}
	var req contactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Completa todos los campos correctamente"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Message = strings.TrimSpace(req.Message)

	payload := map[string]interface{}{
		"embeds": []map[string]interface{}{
			{
				"title": "📬 Nuevo mensaje de contacto — Scanimal",
				"color": 889678, // teal #0f766e
				"fields": []map[string]string{
					{"name": "👤 Nombre", "value": req.Name, "inline": "true"},
					{"name": "📧 Correo", "value": req.Email, "inline": "true"},
					{"name": "💬 Mensaje", "value": req.Message},
				},
				"footer": map[string]string{
					"text": "Scanimal — formulario de contacto",
				},
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Error interno"})
		return
	}

	resp, err := http.Post(discordWebhook, "application/json", bytes.NewBuffer(body)) //nolint:noctx
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "No se pudo enviar el mensaje"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		c.JSON(http.StatusInternalServerError, gin.H{"message": fmt.Sprintf("Error del webhook: %d", resp.StatusCode)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Mensaje enviado correctamente"})
}
