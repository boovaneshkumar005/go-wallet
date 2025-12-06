-- Create wallet_ledger table (Double Entry System)
CREATE TABLE IF NOT EXISTS wallet_ledger (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount BIGINT NOT NULL,
    debit_account VARCHAR(50) NOT NULL,
    credit_account VARCHAR(50) NOT NULL,
    transaction_type VARCHAR(20) NOT NULL CHECK (transaction_type IN ('DEPOSIT', 'WITHDRAW', 'TRANSFER', 'PAYMENT', 'REFUND')),
    status VARCHAR(20) DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'SUCCESS', 'FAILED')),
    idempotency_key VARCHAR(255) UNIQUE,
    reference_id VARCHAR(255),
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_wallet_ledger_user_id ON wallet_ledger(user_id);
CREATE INDEX idx_wallet_ledger_status ON wallet_ledger(status);
CREATE INDEX idx_wallet_ledger_transaction_type ON wallet_ledger(transaction_type);
CREATE INDEX idx_wallet_ledger_idempotency_key ON wallet_ledger(idempotency_key);
CREATE INDEX idx_wallet_ledger_reference_id ON wallet_ledger(reference_id);
CREATE INDEX idx_wallet_ledger_created_at ON wallet_ledger(created_at);


