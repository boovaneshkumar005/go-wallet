package handlers

import (
	"io"
	"net/http"

	"go-wallet-service/internal/service/payment_gateway/stripe"

	"github.com/gin-gonic/gin"
)

type StripeHandler struct {
	webhookHandler *stripe.WebhookHandler
}

func NewStripeHandler(webhookHandler *stripe.WebhookHandler) *StripeHandler {
	return &StripeHandler{webhookHandler: webhookHandler}
}

func (h *StripeHandler) HandleWebhook(c *gin.Context) {
	// Read raw body
	body, err := stripe.ReadBody(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read body"})
		return
	}

	// Get signature from header
	signature := c.GetHeader("Stripe-Signature")
	if signature == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "stripe signature required"})
		return
	}

	// Handle webhook
	if err := h.webhookHandler.HandleWebhook(body, signature); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

// Helper to read body without consuming it
func readBody(reader io.Reader) ([]byte, error) {
	return io.ReadAll(reader)
}


