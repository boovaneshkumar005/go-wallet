package stripe

import (
	"errors"
	"fmt"

	"go-wallet-service/internal/config"

	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v78"
	"github.com/stripe/stripe-go/v78/paymentintent"
	"github.com/stripe/stripe-go/v78/refund"
)

type Client struct {
	apiKey string
}

func NewStripeClient(cfg *config.Config) (*Client, error) {
	if cfg.Stripe.SecretKey == "" {
		return nil, errors.New("stripe secret key is required")
	}
	stripe.Key = cfg.Stripe.SecretKey
	return &Client{apiKey: cfg.Stripe.SecretKey}, nil
}

// ConvertRupeesToPaise converts rupees to paise (smallest currency unit)
func ConvertRupeesToPaise(rupees float64) int64 {
	return int64(rupees * 100)
}

// ConvertPaiseToRupees converts paise to rupees
func ConvertPaiseToRupees(paise int64) float64 {
	return float64(paise) / 100.0
}

// CreatePaymentIntent creates a Stripe PaymentIntent
// amount is in paise (smallest currency unit)
func (c *Client) CreatePaymentIntent(amount int64, currency string, userID uuid.UUID, metadata map[string]string) (*stripe.PaymentIntent, error) {
	if currency == "" {
		currency = "inr"
	}

	// Convert paise to smallest currency unit for Stripe
	// For INR, Stripe uses paise, so we pass amount directly
	stripeAmount := amount

	params := &stripe.PaymentIntentParams{
		Amount:   stripe.Int64(stripeAmount),
		Currency: stripe.String(currency),
		Metadata: map[string]string{
			"user_id": userID.String(),
		},
	}

	// Add additional metadata
	for k, v := range metadata {
		params.Metadata[k] = v
	}

	pi, err := paymentintent.New(params)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment intent: %w", err)
	}

	return pi, nil
}

// RetrievePaymentIntent retrieves a PaymentIntent by ID
func (c *Client) RetrievePaymentIntent(id string) (*stripe.PaymentIntent, error) {
	pi, err := paymentintent.Get(id, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve payment intent: %w", err)
	}
	return pi, nil
}

// CreateRefund creates a refund for a PaymentIntent
// amount is in paise, if 0, full refund
func (c *Client) CreateRefund(paymentIntentID string, amount int64) (*stripe.Refund, error) {
	params := &stripe.RefundParams{
		PaymentIntent: stripe.String(paymentIntentID),
	}

	if amount > 0 {
		params.Amount = stripe.Int64(amount)
	}

	ref, err := refund.New(params)
	if err != nil {
		return nil, fmt.Errorf("failed to create refund: %w", err)
	}

	return ref, nil
}

// ConfirmPaymentIntent confirms a PaymentIntent
func (c *Client) ConfirmPaymentIntent(id string) (*stripe.PaymentIntent, error) {
	pi, err := paymentintent.Confirm(id, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to confirm payment intent: %w", err)
	}
	return pi, nil
}

