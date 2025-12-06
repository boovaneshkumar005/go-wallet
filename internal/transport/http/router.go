package http

import (
	"go-wallet-service/internal/config"
	"go-wallet-service/internal/service/audit"
	"go-wallet-service/internal/service/kyc"
	"go-wallet-service/internal/service/ledger"
	"go-wallet-service/internal/service/payment_gateway/stripe"
	"go-wallet-service/internal/service/user"
	"go-wallet-service/internal/service/wallet"
	"go-wallet-service/internal/transport/http/handlers"
	"go-wallet-service/pkg/idempotency"
	"go-wallet-service/pkg/jwt"
	"go-wallet-service/pkg/middleware"
	"go-wallet-service/pkg/redis"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	cfg *config.Config,
	userSvc *user.Service,
	walletSvc *wallet.Service,
	ledgerSvc *ledger.Service,
	kycSvc *kyc.Service,
	auditSvc *audit.Service,
	stripeClient *stripe.Client,
	webhookHandler *stripe.WebhookHandler,
	redisClient *redis.Client,
	jwtService *jwt.JWTService,
) *gin.Engine {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Initialize idempotency service
	idempotencySvc := idempotency.NewIdempotencyService(redisClient, 24)

	// Initialize handlers
	userHandler := handlers.NewUserHandler(userSvc)
	walletHandler := handlers.NewWalletHandler(walletSvc, stripeClient)
	ledgerHandler := handlers.NewLedgerHandler(ledgerSvc)
	kycHandler := handlers.NewKYCHandler(kycSvc)
	stripeHandler := handlers.NewStripeHandler(webhookHandler)

	// Public routes
	api := router.Group("/api/v1")
	{
		api.POST("/auth/register", userHandler.Register)
		api.POST("/auth/login", userHandler.Login)
		api.POST("/webhooks/stripe", stripeHandler.HandleWebhook)
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(jwtService))
	protected.Use(middleware.IdempotencyMiddleware(idempotencySvc))
	protected.Use(middleware.AuditMiddleware(auditSvc))
	{
		// User routes
		protected.GET("/user/profile", userHandler.GetProfile)

		// Wallet routes
		protected.GET("/wallet", walletHandler.GetWallet)
		protected.POST("/wallet/deposit", walletHandler.Deposit)
		protected.POST("/wallet/withdraw", walletHandler.Withdraw)
		protected.POST("/wallet/transfer", walletHandler.Transfer)

		// Ledger routes
		protected.GET("/wallet/ledger", ledgerHandler.GetLedger)

		// KYC routes
		protected.GET("/kyc", kycHandler.GetKYCStatus)
		protected.POST("/kyc/upgrade/minimal", kycHandler.UpgradeToMinimal)
		protected.POST("/kyc/upgrade/full", kycHandler.UpgradeToFull)
	}

	return router
}


