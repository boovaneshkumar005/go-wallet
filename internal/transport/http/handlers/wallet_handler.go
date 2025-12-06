package handlers

import (
	"net/http"

	"go-wallet-service/internal/service/payment_gateway/stripe"
	"go-wallet-service/internal/service/wallet"
	"go-wallet-service/pkg/middleware"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WalletHandler struct {
	walletSvc    *wallet.Service
	stripeClient *stripe.Client
}

func NewWalletHandler(walletSvc *wallet.Service, stripeClient *stripe.Client) *WalletHandler {
	return &WalletHandler{
		walletSvc:    walletSvc,
		stripeClient: stripeClient,
	}
}

type DepositRequest struct {
	Amount   float64 `json:"amount" binding:"required,gt=0"` // Amount in rupees
	Currency string  `json:"currency"`
}

type DepositResponse struct {
	ClientSecret string `json:"client_secret"`
	PaymentIntentID string `json:"payment_intent_id"`
}

func (h *WalletHandler) GetWallet(c *gin.Context) {
	userID := middleware.GetUserID(c)
	wallet, err := h.walletSvc.GetWallet(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"wallet": wallet})
}

func (h *WalletHandler) Deposit(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req DepositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert rupees to paise
	amountPaise := stripe.ConvertRupeesToPaise(req.Amount)
	currency := req.Currency
	if currency == "" {
		currency = "inr"
	}

	// Create PaymentIntent
	pi, err := h.stripeClient.CreatePaymentIntent(amountPaise, currency, userID, map[string]string{
		"source": "wallet_deposit",
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create payment intent"})
		return
	}

	c.JSON(http.StatusOK, DepositResponse{
		ClientSecret:     pi.ClientSecret,
		PaymentIntentID: pi.ID,
	})
}

type WithdrawRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"` // Amount in rupees
}

func (h *WalletHandler) Withdraw(c *gin.Context) {
	userID := middleware.GetUserID(c)
	var req WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert rupees to paise
	amountPaise := stripe.ConvertRupeesToPaise(req.Amount)
	idempotencyKey := c.GetString("idempotency_key")
	if idempotencyKey == "" {
		idempotencyKey = uuid.New().String()
	}

	err := h.walletSvc.DebitUser(userID, amountPaise, idempotencyKey, "", nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "withdrawal successful"})
}

type TransferRequest struct {
	ToUserID uuid.UUID `json:"to_user_id" binding:"required"`
	Amount   float64   `json:"amount" binding:"required,gt=0"` // Amount in rupees
}

func (h *WalletHandler) Transfer(c *gin.Context) {
	fromUserID := middleware.GetUserID(c)
	var req TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert rupees to paise
	amountPaise := stripe.ConvertRupeesToPaise(req.Amount)
	idempotencyKey := c.GetString("idempotency_key")
	if idempotencyKey == "" {
		idempotencyKey = uuid.New().String()
	}

	err := h.walletSvc.Transfer(fromUserID, req.ToUserID, amountPaise, idempotencyKey, "", nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "transfer successful"})
}


