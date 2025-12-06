# Architecture Diagram

## System Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         CLIENT LAYER                            │
│  (Web App / Mobile App / Postman / Stripe Dashboard)            │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             │ HTTPS/REST API
                             │
┌────────────────────────────▼────────────────────────────────────┐
│                    HTTP TRANSPORT LAYER                         │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  Gin Router                                               │   │
│  │  - /api/v1/auth/*                                         │   │
│  │  - /api/v1/wallet/*                                       │   │
│  │  - /api/v1/webhooks/stripe                                │   │
│  └──────────────────────────────────────────────────────────┘   │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  Middleware Stack                                          │   │
│  │  - Auth (JWT)                                              │   │
│  │  - Idempotency (Redis)                                     │   │
│  │  - Audit Logging                                           │   │
│  │  - Rate Limiting (Future)                                  │   │
│  └──────────────────────────────────────────────────────────┘   │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  HTTP Handlers                                            │   │
│  │  - UserHandler                                            │   │
│  │  - WalletHandler                                           │   │
│  │  - KYCHandler                                              │   │
│  │  - LedgerHandler                                           │   │
│  │  - StripeHandler                                           │   │
│  └──────────────────────────────────────────────────────────┘   │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             │ Service Calls
                             │
┌────────────────────────────▼────────────────────────────────────┐
│                      SERVICE LAYER                               │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  User Service                                             │   │
│  │  - Register()                                             │   │
│  │  - Login()                                                │   │
│  │  - GetUser()                                              │   │
│  └──────────────────────────────────────────────────────────┘   │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  Wallet Service                                           │   │
│  │  - GetWallet()                                            │   │
│  │  - CreditUser() ──┐                                       │   │
│  │  - DebitUser()    │                                       │   │
│  │  - Transfer()     │                                       │   │
│  └───────────────────┼───────────────────────────────────────┘   │
│                      │                                            │
│  ┌───────────────────▼───────────────────────────────────────┐   │
│  │  Ledger Service (Double Entry)                            │   │
│  │  - CreateEntry() [ACID Transaction]                       │   │
│  │    ├─> Create Ledger Entry                               │   │
│  │    ├─> Update Wallet Balance                              │   │
│  │    └─> Mark Entry Status                                 │   │
│  └──────────────────────────────────────────────────────────┘   │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  KYC Service                                              │   │
│  │  - GetKYCStatus()                                         │   │
│  │  - UpgradeToMinimal()                                     │   │
│  │  - UpgradeToFull()                                        │   │
│  └──────────────────────────────────────────────────────────┘   │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  Fraud Service                                            │   │
│  │  - CheckTransaction() ──┐                                  │   │
│  │  - RecordFailure()      │                                  │   │
│  │  - CheckKYCStatus()     │                                  │   │
│  └─────────────────────────┼──────────────────────────────────┘   │
│                            │                                        │
│  ┌─────────────────────────▼──────────────────────────────────┐   │
│  │  Audit Service                                             │   │
│  │  - Log()                                                   │   │
│  │  - GetUserLogs()                                           │   │
│  └──────────────────────────────────────────────────────────┘   │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  Stripe Service                                            │   │
│  │  - CreatePaymentIntent()                                   │   │
│  │  - RetrievePaymentIntent()                                 │   │
│  │  - CreateRefund()                                         │   │
│  │  - HandleWebhook() ──┐                                     │   │
│  └──────────────────────┼────────────────────────────────────┘   │
│                          │                                          │
│  ┌───────────────────────▼────────────────────────────────────┐   │
│  │  Reconciliation Service                                    │   │
│  │  - RunReconciliation() [Cron Job]                          │   │
│  └──────────────────────────────────────────────────────────┘   │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             │ Repository Calls
                             │
┌────────────────────────────▼────────────────────────────────────┐
│                    REPOSITORY LAYER                              │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐        │
│  │   User   │  │  Wallet  │  │  Ledger  │  │   KYC    │        │
│  │   Repo   │  │   Repo   │  │   Repo   │  │   Repo   │        │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘        │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐                      │
│  │  Audit   │  │  Fraud    │  │Reconcile │                      │
│  │   Repo   │  │   Repo    │  │   Repo   │                      │
│  └──────────┘  └──────────┘  └──────────┘                      │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             │ SQL Queries
                             │
┌────────────────────────────▼────────────────────────────────────┐
│                    DATA LAYER                                  │
│  ┌──────────────────────┐        ┌──────────────────────┐     │
│  │   PostgreSQL         │        │      Redis           │     │
│  │                      │        │                      │     │
│  │  - users             │        │  - Idempotency Keys   │     │
│  │  - wallet_accounts   │        │  - Rate Limiting     │     │
│  │  - wallet_ledger     │        │  - Session Cache     │     │
│  │  - kycs              │        │                      │     │
│  │  - audit_logs        │        │                      │     │
│  │  - fraud_flags       │        │                      │     │
│  │  - reconciliation    │        │                      │     │
│  └──────────────────────┘        └──────────────────────┘     │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│                    EXTERNAL SERVICES                            │
│  ┌──────────────────────────────────────────────────────────┐  │
│  │  Stripe API                                                │  │
│  │  - Payment Processing                                      │  │
│  │  - Webhook Events ───────────────┐                         │  │
│  └──────────────────────────────────┼─────────────────────────┘  │
│                                     │                            │
│                                     │ Webhook POST               │
│                                     │                            │
│  ┌──────────────────────────────────▼─────────────────────────┐  │
│  │  Stripe Webhook Handler                                     │  │
│  │  - payment_intent.succeeded                                 │  │
│  │  - payment_intent.payment_failed                            │  │
│  │  - charge.refunded                                           │  │
│  │                                                              │  │
│  │  On Success:                                                │  │
│  │  └─> WalletService.CreditUser()                             │  │
│  │      └─> LedgerService.CreateEntry()                        │  │
│  │          └─> ACID Transaction                               │  │
│  └──────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

## Data Flow: Deposit Transaction

```
1. Client Request
   POST /api/v1/wallet/deposit
   { "amount": 1000 }
   ↓
2. Auth Middleware
   Validate JWT Token
   ↓
3. Idempotency Middleware
   Check Redis for duplicate request
   ↓
4. WalletHandler.Deposit()
   ↓
5. StripeClient.CreatePaymentIntent()
   → Stripe API
   ← PaymentIntent with client_secret
   ↓
6. Return client_secret to client
   ↓
7. Client completes payment via Stripe.js
   ↓
8. Stripe sends webhook
   POST /api/v1/webhooks/stripe
   ↓
9. WebhookHandler.HandleWebhook()
   - Validate signature
   - Parse event
   ↓
10. On payment_intent.succeeded:
    WalletService.CreditUser()
    ↓
11. LedgerService.CreateEntry()
    BEGIN TRANSACTION
    ├─> Insert ledger entry
    ├─> Update wallet balance
    └─> Mark entry as SUCCESS
    COMMIT
    ↓
12. AuditService.Log()
    Insert audit log
    ↓
13. Return 200 OK to Stripe
```

## Double-Entry Ledger Flow

```
DEPOSIT Example:
┌─────────────┬──────────────┬─────────────┬──────────────┐
│ Entry ID    │ Debit        │ Credit      │ Amount       │
├─────────────┼──────────────┼─────────────┼──────────────┤
│ uuid-1      │ EXTERNAL     │ WALLET      │ 100000 paise │
└─────────────┴──────────────┴─────────────┴──────────────┘

WITHDRAW Example:
┌─────────────┬──────────────┬─────────────┬──────────────┐
│ Entry ID    │ Debit        │ Credit      │ Amount       │
├─────────────┼──────────────┼─────────────┼──────────────┤
│ uuid-2      │ WALLET       │ EXTERNAL    │ 50000 paise  │
└─────────────┴──────────────┴─────────────┴──────────────┘

TRANSFER Example:
┌─────────────┬──────────────┬─────────────┬──────────────┐
│ Entry ID    │ Debit        │ Credit      │ Amount       │
├─────────────┼──────────────┼─────────────┼──────────────┤
│ uuid-3      │ WALLET (A)   │ WALLET (B)  │ 20000 paise  │
└─────────────┴──────────────┴─────────────┴──────────────┘
```

## Component Responsibilities

### Domain Layer
- Pure business entities
- No dependencies on infrastructure
- Defines core types and constants

### Repository Layer
- Data access abstraction
- GORM-based implementations
- Handles all database operations

### Service Layer
- Business logic orchestration
- Transaction management
- Cross-cutting concerns (fraud, audit)

### Transport Layer
- HTTP request/response handling
- Input validation
- Error formatting

### Infrastructure
- Database connections
- Redis connections
- External API clients (Stripe)


