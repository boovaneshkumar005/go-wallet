package middleware

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"time"

	"go-wallet-service/pkg/idempotency"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func IdempotencyMiddleware(idempotencySvc *idempotency.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only apply to POST, PUT, PATCH methods
		if c.Request.Method != http.MethodPost && c.Request.Method != http.MethodPut && c.Request.Method != http.MethodPatch {
			c.Next()
			return
		}

		// Get idempotency key from header
		idempotencyKey := c.GetHeader("Idempotency-Key")

		// Get user ID if available
		userID := GetUserID(c)
		userIDStr := ""
		if userID != uuid.Nil {
			userIDStr = userID.String()
		}

		// Read request body
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
			c.Abort()
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		// Generate key if not provided in header
		if idempotencyKey == "" {
			var body interface{}
			if len(bodyBytes) > 0 {
				// Try to parse as JSON for key generation
				_ = c.ShouldBindJSON(&body)
			}
			idempotencyKey = idempotencySvc.GenerateKey(userIDStr, c.Request.URL.Path, body)
		}

		// Check if request was already processed
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		exists, err := idempotencySvc.CheckAndSet(ctx, idempotencyKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "idempotency check failed"})
			c.Abort()
			return
		}

		if exists {
			// Return cached response
			response, err := idempotencySvc.GetResponse(ctx, idempotencyKey)
			if err == nil && response != "" {
				c.Data(http.StatusOK, "application/json", []byte(response))
				c.Abort()
				return
			}
		}

		// Store idempotency key for response caching
		c.Set("idempotency_key", idempotencyKey)
		c.Next()
	}
}

