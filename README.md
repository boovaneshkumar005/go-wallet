# Go Wallet Service

A production-grade Golang wallet system with Stripe integration, built using clean/hexagonal architecture principles.

## 🏗️ Architecture

```
go-wallet-service/
├── cmd/
│   └── api/              # Application entry point
├── internal/
│   ├── config/           # Configuration management
│   ├── domain/           # Domain entities (User, Wallet, Ledger, etc.)
│   ├── repository/       # Data access layer (GORM)
│   ├── service/          # Business logic layer
│   │   ├── user/
│   │   ├── wallet/
│   │   ├── ledger/
│   │   ├── kyc/
│   │   ├── audit/
│   │   ├── fraud/
│   │   ├── reconciliation/
│   │   └── payment_gateway/
│   │       └── stripe/   # Stripe SDK wrapper
│   └── transport/
│       └── http/         # HTTP handlers and routes
├── pkg/                  # Shared utilities
│   ├── database/         # Database connection
│   ├── redis/            # Redis client
│   ├── jwt/              # JWT authentication
│   ├── password/         # Password hashing
│   ├── idempotency/     # Idempotency service
│   └── middleware/       # HTTP middleware
├── migrations/           # SQL migrations
├── config/               # Configuration files
└── docker-compose.yml    # Docker setup
```

## ✨ Features

### Core Features
- **User Management**: Registration, authentication with JWT
- **Wallet System**: Double-entry ledger system with ACID transactions
- **KYC Management**: Three-tier KYC (NONE, MINIMAL, FULL)
- **Fraud Detection**: Transaction limits, amount checks, failure tracking
- **Audit Logging**: Comprehensive audit trail for all sensitive operations
- **Idempotency**: Redis-based idempotency for all financial operations
- **Reconciliation**: Daily reconciliation with settlement files

### Stripe Integration
- Payment Intent creation for deposits
- Webhook handling for payment events
- Automatic wallet crediting on successful payments
- Refund support
- Full audit logging of Stripe events

## 🚀 Quick Start

### Prerequisites
- Go 1.22+
- PostgreSQL 16+
- Redis 7+
- Docker & Docker Compose (optional)
- Stripe account with API keys

### 1. Clone and Setup

```bash
git clone <repository-url>
cd go-wallet-service
```

### 2. Configure Environment

Copy `.env.example` to `.env` and update with your values:

```bash
cp .env.example .env
```

Edit `.env`:
```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=wallet_user
DB_PASSWORD=wallet_pass
DB_NAME=wallet_db

# Redis
REDIS_URL=localhost:6379

# JWT
JWT_SECRET=your-super-secret-jwt-key-min-32-chars

# Stripe (get from https://dashboard.stripe.com/apikeys)
STRIPE_SECRET_KEY=sk_test_...
STRIPE_PUBLISHABLE_KEY=pk_test_...
STRIPE_WEBHOOK_SECRET=whsec_...
```

### 3. Start Services with Docker

```bash
docker-compose up -d
```

This will start:
- PostgreSQL on port 5432
- Redis on port 6379
- Wallet service on port 8080

### 4. Run Migrations

Migrations are automatically applied on startup via GORM AutoMigrate. For manual SQL migrations:

```bash
psql -h localhost -U wallet_user -d wallet_db -f migrations/001_create_users.sql
# ... repeat for all migration files
```

### 5. Build and Run

```bash
# Install dependencies
go mod download

# Build
go build -o wallet-service ./cmd/api

# Run
./wallet-service
```

Or run directly:
```bash
go run ./cmd/api
```

## 📡 API Endpoints

### Authentication

#### Register
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123",
  "full_name": "John Doe",
  "phone": "+1234567890"
}
```

#### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123"
}

Response:
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": { ... }
}
```

### Wallet Operations

All wallet endpoints require authentication (Bearer token).

#### Get Wallet Balance
```http
GET /api/v1/wallet
Authorization: Bearer <token>
```

#### Deposit (Create Payment Intent)
```http
POST /api/v1/wallet/deposit
Authorization: Bearer <token>
Content-Type: application/json
Idempotency-Key: <optional-unique-key>

{
  "amount": 1000.50,  // Amount in rupees
  "currency": "inr"
}

Response:
{
  "client_secret": "pi_xxx_secret_xxx",
  "payment_intent_id": "pi_xxx"
}
```

**Frontend Integration:**
```javascript
// Use Stripe.js to complete payment
const stripe = Stripe('pk_test_...');
const { clientSecret } = await createPaymentIntent();

const { error, paymentIntent } = await stripe.confirmCardPayment(clientSecret, {
  payment_method: {
    card: cardElement,
  }
});
```

#### Withdraw
```http
POST /api/v1/wallet/withdraw
Authorization: Bearer <token>
Content-Type: application/json
Idempotency-Key: <optional-unique-key>

{
  "amount": 500.00
}
```

#### Transfer
```http
POST /api/v1/wallet/transfer
Authorization: Bearer <token>
Content-Type: application/json
Idempotency-Key: <optional-unique-key>

{
  "to_user_id": "uuid-of-receiver",
  "amount": 200.00
}
```

#### Get Ledger Entries
```http
GET /api/v1/wallet/ledger?limit=50&offset=0
Authorization: Bearer <token>
```

### KYC Management

#### Get KYC Status
```http
GET /api/v1/kyc
Authorization: Bearer <token>
```

#### Upgrade to Minimal KYC
```http
POST /api/v1/kyc/upgrade/minimal
Authorization: Bearer <token>
Content-Type: application/json

{
  "document_type": "AADHAAR",
  "document_number": "1234 5678 9012"
}
```

#### Upgrade to Full KYC
```http
POST /api/v1/kyc/upgrade/full
Authorization: Bearer <token>
Content-Type: application/json

{
  "document_type": "PAN",
  "document_number": "ABCDE1234F"
}
```

### Stripe Webhooks

```http
POST /api/v1/webhooks/stripe
Stripe-Signature: <stripe-signature>
Content-Type: application/json

<stripe-event-payload>
```

## 🔌 Stripe Integration

### Setup Stripe

1. **Get API Keys**
   - Go to [Stripe Dashboard](https://dashboard.stripe.com/apikeys)
   - Copy your test secret key and publishable key
   - Add to `.env`

2. **Setup Webhook Endpoint**
   - Go to [Stripe Webhooks](https://dashboard.stripe.com/webhooks)
   - Add endpoint: `https://your-domain.com/api/v1/webhooks/stripe`
   - Select events:
     - `payment_intent.succeeded`
     - `payment_intent.payment_failed`
     - `charge.refunded`
   - Copy webhook signing secret to `.env`

### Testing with Stripe CLI

```bash
# Install Stripe CLI
# https://stripe.com/docs/stripe-cli

# Login
stripe login

# Forward webhooks to local server
stripe listen --forward-to localhost:8080/api/v1/webhooks/stripe

# Trigger test events
stripe trigger payment_intent.succeeded
stripe trigger payment_intent.payment_failed
```

### Deposit Flow

1. **Client creates deposit request**
   ```http
   POST /api/v1/wallet/deposit
   { "amount": 1000 }
   ```

2. **Server creates PaymentIntent**
   - Returns `client_secret` to frontend

3. **Frontend completes payment**
   - Uses Stripe.js to confirm payment
   - Payment processed by Stripe

4. **Stripe sends webhook**
   - `payment_intent.succeeded` event
   - Server credits wallet via ledger
   - Double-entry accounting applied
   - Audit log created

## 🗄️ Database Schema

### Core Tables

- **users**: User accounts
- **kycs**: KYC status and documents
- **wallet_accounts**: Wallet balances (read-only, updated by ledger)
- **wallet_ledger**: Double-entry ledger (source of truth)
- **idempotency_keys**: Idempotency tracking
- **audit_logs**: Audit trail
- **fraud_flags**: Fraud detection flags
- **reconciliation_reports**: Daily reconciliation results

### Ledger System

The ledger uses double-entry accounting:
- **Debit Account**: Source of funds (WALLET, EXTERNAL)
- **Credit Account**: Destination of funds (WALLET, EXTERNAL)
- **Transaction Types**: DEPOSIT, WITHDRAW, TRANSFER, PAYMENT, REFUND

Example deposit entry:
```
Debit:  EXTERNAL  (Stripe)
Credit: WALLET    (User's wallet)
Amount: 100000    (1000.00 INR in paise)
```

## 🔒 Security Features

- **JWT Authentication**: Secure token-based auth
- **Password Hashing**: bcrypt with salt
- **Idempotency**: Prevents duplicate transactions
- **Fraud Detection**: 
  - Transaction rate limiting
  - Amount limits
  - Failure tracking
  - KYC-based restrictions
- **Audit Logging**: All sensitive operations logged
- **ACID Transactions**: Database-level consistency

## 🧪 Testing

### Unit Tests
```bash
go test ./internal/service/...
```

### Integration Tests
```bash
go test ./internal/transport/http/...
```

### Manual Testing with Postman

Import the Postman collection (see `postman/` directory) or use the examples above.

## 📊 Monitoring & Observability

### Health Check
```http
GET /health
```

### Audit Logs
All operations are logged to `audit_logs` table. Query examples:

```sql
-- Get user's audit logs
SELECT * FROM audit_logs WHERE user_id = '...' ORDER BY created_at DESC;

-- Get failed operations
SELECT * FROM audit_logs WHERE response_status >= 400;
```

## 🔄 Reconciliation

The reconciliation service runs daily (configurable via cron schedule) to:
1. Load settlement file from Stripe
2. Compare with ledger entries
3. Generate discrepancy reports
4. Store in `reconciliation_reports` table

To run manually:
```go
// In your code
reconSvc.RunReconciliation(time.Now())
```

## 🐳 Docker Deployment

### Build Image
```bash
docker build -t wallet-service .
```

### Run with Docker Compose
```bash
docker-compose up -d
```

### View Logs
```bash
docker-compose logs -f wallet-service
```

## 📝 Configuration

Configuration is loaded from:
1. `config/config.yaml` (base config)
2. `.env` file (overrides)

Key configuration options:
- Database connection settings
- Redis connection
- JWT secret and expiry
- Stripe API keys
- Fraud detection thresholds
- Reconciliation schedule

## 🏗️ Architecture Decisions

### Why GORM over SQLC?
- Faster development for MVP
- Automatic migrations
- Easier to maintain for small teams
- Can migrate to SQLC later if needed

### Why Double-Entry Ledger?
- Financial accuracy
- Audit trail
- Balance reconciliation
- Industry standard for fintech

### Why Redis for Idempotency?
- Fast lookups
- TTL support
- Distributed-friendly
- Low latency

## 🚨 Production Checklist

Before deploying to production:

- [ ] Change JWT secret to strong random value
- [ ] Use production Stripe keys
- [ ] Enable SSL/TLS
- [ ] Set up proper database backups
- [ ] Configure Redis persistence
- [ ] Set up monitoring and alerting
- [ ] Enable rate limiting
- [ ] Review and tune fraud rules
- [ ] Set up log aggregation
- [ ] Configure CORS properly
- [ ] Enable request/response logging
- [ ] Set up CI/CD pipeline
- [ ] Load testing
- [ ] Security audit

## 📚 Additional Resources

- [Stripe API Documentation](https://stripe.com/docs/api)
- [Stripe Webhooks Guide](https://stripe.com/docs/webhooks)
- [Gin Framework Docs](https://gin-gonic.com/docs/)
- [GORM Documentation](https://gorm.io/docs/)

## 📖 Additional Documentation

- [Architecture Diagram](./docs/ARCHITECTURE.md) - Detailed system architecture
- [OpenAPI Specification](./docs/openapi.yaml) - Complete API specification
- [Stripe Setup Guide](./docs/STRIPE_SETUP.md) - Detailed Stripe integration guide
- [Postman Collection](./postman/wallet-service.postman_collection.json) - Import into Postman for testing

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

[Your License Here]

## 👥 Support

For issues and questions:
- Open an issue on GitHub
- Contact: [your-email@example.com]

---

**Built with ❤️ using Go, PostgreSQL, Redis, and Stripe**

