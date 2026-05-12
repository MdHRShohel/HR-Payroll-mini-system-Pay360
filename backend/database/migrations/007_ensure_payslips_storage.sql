ALTER TABLE payslips
    ADD COLUMN IF NOT EXISTS file_name VARCHAR(255),
    ADD COLUMN IF NOT EXISTS file_size BIGINT,
    ADD COLUMN IF NOT EXISTS pdf_data BYTEA,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP;

UPDATE payslips
SET file_name = CONCAT('payslip_', payroll_id, '.pdf')
WHERE file_name IS NULL OR file_name = '';

UPDATE payslips
SET file_size = 0
WHERE file_size IS NULL;

ALTER TABLE payslips
    ALTER COLUMN file_name SET NOT NULL,
    ALTER COLUMN file_name SET DEFAULT '',
    ALTER COLUMN file_size SET NOT NULL,
    ALTER COLUMN file_size SET DEFAULT 0,
    ALTER COLUMN updated_at SET DEFAULT CURRENT_TIMESTAMP;

CREATE UNIQUE INDEX IF NOT EXISTS idx_payslips_payroll_unique ON payslips(payroll_id);
