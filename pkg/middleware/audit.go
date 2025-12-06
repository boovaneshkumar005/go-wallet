package middleware

import (
	"bytes"
	"io"
	"time"

	"go-wallet-service/internal/domain"
	"go-wallet-service/internal/service/audit"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func AuditMiddleware(auditSvc *audit.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip audit for health checks and static files
		if c.Request.URL.Path == "/health" || c.Request.URL.Path == "/metrics" {
			c.Next()
			return
		}

		// Read request body
		bodyBytes, _ := io.ReadAll(c.Request.Body)
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		var requestBody interface{}
		if len(bodyBytes) > 0 {
			_ = c.ShouldBindJSON(&requestBody)
		}

		// Get user ID if available
		userID := GetUserID(c)
		var userIDPtr *uuid.UUID
		if userID != uuid.Nil {
			userIDPtr = &userID
		}

		// Start timer
		start := time.Now()

		// Process request
		c.Next()

		// Log after request
		var requestBodyJSONB domain.JSONB
		if requestBody != nil {
			if rb, ok := requestBody.(map[string]interface{}); ok {
				requestBodyJSONB = domain.JSONB(rb)
			} else {
				requestBodyJSONB = domain.JSONB{"data": requestBody}
			}
		}

		auditSvc.Log(audit.CreateAuditLogRequest{
			UserID:         userIDPtr,
			Action:         c.Request.Method + " " + c.Request.URL.Path,
			ResourceType:   "http_request",
			IPAddress:      c.ClientIP(),
			UserAgent:      c.Request.UserAgent(),
			RequestBody:    requestBodyJSONB,
			ResponseStatus: c.Writer.Status(),
			Metadata: domain.JSONB{
				"duration_ms": time.Since(start).Milliseconds(),
				"method":      c.Request.Method,
				"path":        c.Request.URL.Path,
			},
		})
	}
}
