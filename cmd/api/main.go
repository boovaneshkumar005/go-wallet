package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-wallet-service/internal/config"
	"go-wallet-service/internal/repository"
	"go-wallet-service/internal/service/audit"
	"go-wallet-service/internal/service/fraud"
	"go-wallet-service/internal/service/kyc"
	"go-wallet-service/internal/service/ledger"
	"go-wallet-service/internal/service/payment_gateway/stripe"
	"go-wallet-service/internal/service/reconciliation"
	"go-wallet-service/internal/service/user"
	"go-wallet-service/internal/service/wallet"
	httptransport "go-wallet-service/internal/transport/http"
	"go-wallet-service/pkg/database"
	"go-wallet-service/pkg/jwt"
	"go-wallet-service/pkg/redis"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := database.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.CloseDB(db)

	// Initialize Redis
	redisClient, err := redis.NewRedisClient(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	// Initialize JWT service
	jwtService := jwt.NewJWTService(cfg.JWT.Secret, cfg.JWT.ExpiryHours)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	kycRepo := repository.NewKYCRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	ledgerRepo := repository.NewLedgerRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	fraudRepo := repository.NewFraudRepository(db)
	reconRepo := repository.NewReconciliationRepository(db)

	// Initialize services
	userSvc := user.NewUserService(userRepo, kycRepo, jwtService)
	kycSvc := kyc.NewKYCService(kycRepo)
	ledgerSvc := ledger.NewLedgerService(ledgerRepo, walletRepo, db)
	walletSvc := wallet.NewWalletService(walletRepo, ledgerSvc)
	auditSvc := audit.NewAuditService(auditRepo)
	_ = fraud.NewFraudService(fraudRepo, redisClient, cfg) // Reserved for future use

	// Initialize Stripe
	stripeClient, err := stripe.NewStripeClient(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize Stripe client: %v", err)
	}

	webhookHandler, err := stripe.NewWebhookHandler(cfg, walletSvc, auditSvc)
	if err != nil {
		log.Fatalf("Failed to initialize Stripe webhook handler: %v", err)
	}

	// Initialize reconciliation service (can be used for cron jobs)
	_ = reconciliation.NewReconciliationService(reconRepo, ledgerRepo)

	// Setup router
	router := httptransport.SetupRouter(
		cfg,
		userSvc,
		walletSvc,
		ledgerSvc,
		kycSvc,
		auditSvc,
		stripeClient,
		webhookHandler,
		redisClient,
		jwtService,
	)

	// Create HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.App.Port),
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %d", cfg.App.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
