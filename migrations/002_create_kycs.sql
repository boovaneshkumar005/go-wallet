-- Create KYC table
CREATE TABLE IF NOT EXISTS kycs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(20) DEFAULT 'NONE' CHECK (status IN ('NONE', 'MINIMAL', 'FULL')),
    document_type VARCHAR(50),
    document_number VARCHAR(255),
    verified_at TIMESTAMP,
    rejected_at TIMESTAMP,
    rejection_reason TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id)
);

CREATE INDEX idx_kycs_user_id ON kycs(user_id);
CREATE INDEX idx_kycs_status ON kycs(status);


