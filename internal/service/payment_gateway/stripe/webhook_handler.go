package stripe

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"go-wallet-service/internal/config"
	"go-wallet-service/internal/domain"
	"go-wallet-service/internal/service/audit"
	"go-wallet-service/internal/service/wallet"

	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/webhook"
)

type WebhookHandler struct {
	webhookSecret string
	walletSvc     *wallet.Service
	auditSvc      *audit.Service
}

func NewWebhookHandler(cfg *config.Config, walletSvc *wallet.Service, auditSvc *audit.Service) (*WebhookHandler, error) {
	if cfg.Stripe.WebhookSecret == "" {
		return nil, errors.New("stripe webhook secret is required")
	}
	return &WebhookHandler{
		webhookSecret: cfg.Stripe.WebhookSecret,
		walletSvc:     walletSvc,
		auditSvc:      auditSvc,
	}, nil
}

func (h *WebhookHandler) HandleWebhook(payload []byte, signature string) error {
	event, err := webhook.ConstructEvent(payload, signature, h.webhookSecret)
	if err != nil {
		return fmt.Errorf("failed to verify webhook signature: %w", err)
	}

	switch event.Type {
	case "payment_intent.succeeded":
		return h.handlePaymentIntentSucceeded(event)
	case "payment_intent.payment_failed":
		return h.handlePaymentIntentFailed(event)
	case "charge.refunded":
		return h.handleChargeRefunded(event)
	default:
		// Log unhandled events
		h.auditSvc.Log(audit.CreateAuditLogRequest{
			Action:         "STRIPE_WEBHOOK_UNHANDLED",
			ResourceType:   "webhook",
			ResourceID:     event.ID,
			Metadata:       domain.JSONB{"event_type": event.Type},
		})
	}

	return nil
}

func (h *WebhookHandler) handlePaymentIntentSucceeded(event stripe.Event) error {
	var paymentIntent stripe.PaymentIntent
	if err := json.Unmarshal(event.Data.Raw, &paymentIntent); err != nil {
		return fmt.Errorf("failed to unmarshal payment intent: %w", err)
	}

	userIDStr, ok := paymentIntent.Metadata["user_id"]
	if !ok {
		return errors.New("user_id not found in payment intent metadata")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return fmt.Errorf("invalid user_id: %w", err)
	}

	// Amount is in smallest currency unit (paise for INR)
	amount := paymentIntent.Amount
	idempotencyKey := fmt.Sprintf("stripe:%s", paymentIntent.ID)
	referenceID := paymentIntent.ID

	metadata := domain.JSONB{
		"payment_intent_id": paymentIntent.ID,
		"stripe_event_id":   event.ID,
		"currency":          string(paymentIntent.Currency),
		"status":            string(paymentIntent.Status),
	}

	// Credit user wallet - this is idempotent
	if err := h.walletSvc.CreditUser(userID, amount, idempotencyKey, referenceID, metadata); err != nil {
		// Log error
		h.auditSvc.Log(audit.CreateAuditLogRequest{
			UserID:         &userID,
			Action:         "WALLET_CREDIT_FAILED",
			ResourceType:   "payment_intent",
			ResourceID:     paymentIntent.ID,
			ErrorMessage:   err.Error(),
			Metadata:       metadata,
		})
		return fmt.Errorf("failed to credit wallet: %w", err)
	}

	// Log successful credit
	h.auditSvc.Log(audit.CreateAuditLogRequest{
		UserID:       &userID,
		Action:       "WALLET_CREDIT_SUCCESS",
		ResourceType: "payment_intent",
		ResourceID:   paymentIntent.ID,
		Metadata:     metadata,
	})

	return nil
}

func (h *WebhookHandler) handlePaymentIntentFailed(event stripe.Event) error {
	var paymentIntent stripe.PaymentIntent
	if err := json.Unmarshal(event.Data.Raw, &paymentIntent); err != nil {
		return fmt.Errorf("failed to unmarshal payment intent: %w", err)
	}

	userIDStr, ok := paymentIntent.Metadata["user_id"]
	if !ok {
		return errors.New("user_id not found in payment intent metadata")
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return fmt.Errorf("invalid user_id: %w", err)
	}

	var failureCode string
	var failureMessage string
	if paymentIntent.LastPaymentError != nil {
		failureCode = string(paymentIntent.LastPaymentError.Code)
		if paymentIntent.LastPaymentError.DeclineCode != "" {
			failureMessage = string(paymentIntent.LastPaymentError.DeclineCode)
		} else {
			failureMessage = "Payment failed"
		}
	} else {
		failureMessage = "Payment failed"
	}

	metadata := domain.JSONB{
		"payment_intent_id": paymentIntent.ID,
		"stripe_event_id":   event.ID,
		"failure_code":      failureCode,
		"failure_message":   failureMessage,
	}

	// Log failure
	h.auditSvc.Log(audit.CreateAuditLogRequest{
		UserID:         &userID,
		Action:         "PAYMENT_FAILED",
		ResourceType:   "payment_intent",
		ResourceID:     paymentIntent.ID,
		ErrorMessage:   failureMessage,
		Metadata:       metadata,
	})

	return nil
}

func (h *WebhookHandler) handleChargeRefunded(event stripe.Event) error {
	var charge stripe.Charge
	if err := json.Unmarshal(event.Data.Raw, &charge); err != nil {
		return fmt.Errorf("failed to unmarshal charge: %w", err)
	}

	// Extract user_id from payment intent metadata if available
	var userID uuid.UUID
	if charge.PaymentIntent != nil {
		pi, err := h.retrievePaymentIntent(charge.PaymentIntent.ID)
		if err == nil {
			if userIDStr, ok := pi.Metadata["user_id"]; ok {
				userID, _ = uuid.Parse(userIDStr)
			}
		}
	}

	metadata := domain.JSONB{
		"charge_id":      charge.ID,
		"payment_intent_id": charge.PaymentIntent.ID,
		"stripe_event_id": event.ID,
		"refund_amount":   charge.AmountRefunded,
	}

	// Log refund
	h.auditSvc.Log(audit.CreateAuditLogRequest{
		UserID:       &userID,
		Action:       "CHARGE_REFUNDED",
		ResourceType: "charge",
		ResourceID:   charge.ID,
		Metadata:     metadata,
	})

	return nil
}

func (h *WebhookHandler) retrievePaymentIntent(id string) (*stripe.PaymentIntent, error) {
	// This would use the stripe client, but for webhook handler we can make a direct call
	// In production, you might want to inject the stripe client
	return nil, errors.New("not implemented - use stripe client")
}

// ReadBody reads the request body for webhook processing
func ReadBody(body io.Reader) ([]byte, error) {
	return io.ReadAll(body)
}

