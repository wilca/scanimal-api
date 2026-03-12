package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/scanimal/api/internal/infrastructure/http/handlers"
	"github.com/stretchr/testify/assert"
)

func setupContactRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/contact", handlers.Contact)
	return r
}

func TestContact_MissingFields(t *testing.T) {
	r := setupContactRouter()

	tests := []struct {
		name string
		body map[string]string
	}{
		{"missing name", map[string]string{"email": "a@b.com", "message": "hello"}},
		{"missing email", map[string]string{"name": "John", "message": "hello"}},
		{"missing message", map[string]string{"name": "John", "email": "a@b.com"}},
		{"empty body", map[string]string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest(http.MethodPost, "/contact", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}

func TestContact_InvalidEmail(t *testing.T) {
	r := setupContactRouter()
	body, _ := json.Marshal(map[string]string{
		"name":    "John",
		"email":   "not-an-email",
		"message": "hello",
	})
	req := httptest.NewRequest(http.MethodPost, "/contact", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
