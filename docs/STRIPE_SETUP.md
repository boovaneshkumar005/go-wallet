# Stripe Integration Setup Guide

## Prerequisites

1. Stripe account (sign up at https://stripe.com)
2. Stripe CLI installed (optional, for local testing)
3. Webhook endpoint accessible from internet (or use Stripe CLI for local testing)

## Step 1: Get API Keys

1. Log in to [Stripe Dashboard](https://dashboard.stripe.com)
2. Navigate to **Developers** → **API keys**
3. Copy your keys:
   - **Publishable key** (starts with `pk_test_` or `pk_live_`)
   - **Secret key** (starts with `sk_test_` or `sk_live_`)

4. Add to your `.env` file:
```env
STRIPE_SECRET_KEY=sk_test_your_secret_key_here
STRIPE_PUBLISHABLE_KEY=pk_test_your_publishable_key_here
```

## Step 2: Setup Webhook Endpoint

### For Production

1. Deploy your wallet service to a public URL (e.g., `https://api.yourdomain.com`)
2. In Stripe Dashboard, go to **Developers** → **Webhooks**
3. Click **Add endpoint**
4. Enter endpoint URL: `https://api.yourdomain.com/api/v1/webhooks/stripe`
5. Select events to listen to:
   - `payment_intent.succeeded`
   - `payment_intent.payment_failed`
   - `charge.refunded`
6. Click **Add endpoint**
7. Copy the **Signing secret** (starts with `whsec_`)
8. Add to your `.env` file:
```env
STRIPE_WEBHOOK_SECRET=whsec_your_webhook_secret_here
```

### For Local Development (Using Stripe CLI)

1. **Install Stripe CLI**:
   ```bash
   # macOS
   brew install stripe/stripe-cli/stripe
   
   # Windows (using Scoop)
   scoop install stripe
   
   # Linux
   # Download from https://github.com/stripe/stripe-cli/releases
   ```

2. **Login to Stripe**:
   ```bash
   stripe login
   ```
   This will open a browser to authenticate.

3. **Forward webhooks to local server**:
   ```bash
   stripe listen --forward-to localhost:8080/api/v1/webhooks/stripe
   ```
   
   This will:
   - Display the webhook signing secret (starts with `whsec_`)
   - Forward all webhook events to your local server
   - Show real-time webhook events in the terminal

4. **Add the signing secret to `.env`**:
   ```env
   STRIPE_WEBHOOK_SECRET=whsec_xxx_from_stripe_cli
   ```

## Step 3: Test Webhooks Locally

### Using Stripe CLI

1. Start your wallet service:
   ```bash
   go run ./cmd/api
   ```

2. In another terminal, start Stripe webhook forwarding:
   ```bash
   stripe listen --forward-to localhost:8080/api/v1/webhooks/stripe
   ```

3. Trigger test events:
   ```bash
   # Test successful payment
   stripe trigger payment_intent.succeeded
   
   # Test failed payment
   stripe trigger payment_intent.payment_failed
   
   # Test refund
   stripe trigger charge.refunded
   ```

### Manual Testing

1. Create a PaymentIntent via API:
   ```bash
   curl -X POST http://localhost:8080/api/v1/wallet/deposit \
     -H "Authorization: Bearer YOUR_TOKEN" \
     -H "Content-Type: application/json" \
     -d '{"amount": 1000, "currency": "inr"}'
   ```

2. Complete payment using Stripe test card:
   - Use Stripe.js in your frontend
   - Test card: `4242 4242 4242 4242`
   - Any future expiry date
   - Any CVC

3. Webhook will be automatically sent when payment completes

## Step 4: Frontend Integration

### Using Stripe.js

```html
<!DOCTYPE html>
<html>
<head>
  <script src="https://js.stripe.com/v3/"></script>
</head>
<body>
  <div id="card-element"></div>
  <button id="submit-button">Pay</button>

  <script>
    const stripe = Stripe('pk_test_YOUR_PUBLISHABLE_KEY');
    
    // Create PaymentIntent
    async function createPaymentIntent(amount) {
      const response = await fetch('http://localhost:8080/api/v1/wallet/deposit', {
        method: 'POST',
        headers: {
          'Authorization': 'Bearer YOUR_TOKEN',
          'Content-Type': 'application/json'
        },
        body: JSON.stringify({ amount, currency: 'inr' })
      });
      
      const { client_secret } = await response.json();
      return client_secret;
    }
    
    // Confirm payment
    async function handlePayment() {
      const clientSecret = await createPaymentIntent(1000);
      
      const { error, paymentIntent } = await stripe.confirmCardPayment(clientSecret, {
        payment_method: {
          card: cardElement,
        }
      });
      
      if (error) {
        console.error('Payment failed:', error);
      } else {
        console.log('Payment succeeded:', paymentIntent);
        // Wallet will be credited via webhook
      }
    }
  </script>
</body>
</html>
```

## Step 5: Verify Webhook Processing

### Check Logs

Your service logs should show:
```
Webhook received: payment_intent.succeeded
Processing payment for user: <user_id>
Ledger entry created: <entry_id>
Wallet credited: <amount>
```

### Check Database

```sql
-- Check ledger entries
SELECT * FROM wallet_ledger 
WHERE reference_id LIKE 'pi_%' 
ORDER BY created_at DESC;

-- Check wallet balance
SELECT * FROM wallet_accounts 
WHERE user_id = '<user_id>';

-- Check audit logs
SELECT * FROM audit_logs 
WHERE action LIKE '%STRIPE%' OR action LIKE '%PAYMENT%'
ORDER BY created_at DESC;
```

## Step 6: Production Checklist

- [ ] Use production Stripe keys (`pk_live_` and `sk_live_`)
- [ ] Webhook endpoint is publicly accessible
- [ ] Webhook signing secret is securely stored
- [ ] SSL/TLS enabled on webhook endpoint
- [ ] Webhook events are logged and monitored
- [ ] Error handling for webhook failures
- [ ] Idempotency checks are working
- [ ] Test with real payment (small amount)
- [ ] Monitor Stripe Dashboard for webhook delivery status

## Troubleshooting

### Webhook Not Received

1. **Check endpoint URL**: Must be publicly accessible
2. **Check firewall**: Port 8080 must be open (or use reverse proxy)
3. **Check Stripe Dashboard**: View webhook delivery logs
4. **Use Stripe CLI**: For local testing, use `stripe listen`

### Webhook Signature Verification Failed

1. **Check webhook secret**: Must match the one from Stripe Dashboard
2. **Check request body**: Must be raw bytes, not parsed JSON
3. **Check signature header**: Must include `Stripe-Signature` header

### Payment Succeeded but Wallet Not Credited

1. **Check webhook logs**: Verify webhook was received
2. **Check ledger entries**: Look for failed entries
3. **Check audit logs**: Look for error messages
4. **Check idempotency**: Ensure idempotency key is unique

## Additional Resources

- [Stripe API Documentation](https://stripe.com/docs/api)
- [Stripe Webhooks Guide](https://stripe.com/docs/webhooks)
- [Stripe Testing Guide](https://stripe.com/docs/testing)
- [Stripe CLI Documentation](https://stripe.com/docs/stripe-cli)

