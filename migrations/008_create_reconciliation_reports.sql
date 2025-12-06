-- Create reconciliation_reports table
CREATE TABLE IF NOT EXISTS reconciliation_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_date DATE NOT NULL,
    total_settlement_amount BIGINT NOT NULL,
    total_ledger_amount BIGINT NOT NULL,
    discrepancy_amount BIGINT NOT NULL,
    matched_count INT DEFAULT 0,
    unmatched_count INT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'IN_PROGRESS', 'COMPLETED', 'FAILED')),
    details JSONB,
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_reconciliation_reports_report_date ON reconciliation_reports(report_date);
CREATE INDEX idx_reconciliation_reports_status ON reconciliation_reports(status);


