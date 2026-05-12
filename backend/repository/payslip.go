package repository

import (
	"context"
	"database/sql"
	"pay360.com/backend/models"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type PayslipRepository struct {
	db *sql.DB
}

func NewPayslipRepository(db *sql.DB) *PayslipRepository {
	return &PayslipRepository{db: db}
}

func (r *PayslipRepository) Create(ctx context.Context, payslip *models.Payslip) (*models.Payslip, error) {
	id := uuid.New().String()
	query := `
		INSERT INTO payslips (id, payroll_id, file_name, file_size, pdf_data, generated_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (payroll_id) DO UPDATE
		SET file_name = EXCLUDED.file_name,
			file_size = EXCLUDED.file_size,
			pdf_data = EXCLUDED.pdf_data,
			generated_at = EXCLUDED.generated_at,
			updated_at = NOW()
		RETURNING id, payroll_id, file_name, file_size, pdf_data, generated_at, created_at, updated_at
	`

	now := time.Now()
	var result models.Payslip
	err := r.db.QueryRowContext(ctx, query, id, payslip.PayrollID, payslip.FileName, payslip.FileSize, payslip.PdfData, now, now, now).
		Scan(&result.ID, &result.PayrollID, &result.FileName, &result.FileSize, &result.PdfData, &result.GeneratedAt, &result.CreatedAt, &result.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			updateQuery := `
				UPDATE payslips
				SET file_name = $2,
					file_size = $3,
					pdf_data = $4,
					generated_at = $5,
					updated_at = $6
				WHERE payroll_id = $1
				RETURNING id, payroll_id, file_name, file_size, pdf_data, generated_at, created_at, updated_at
			`
			updateErr := r.db.QueryRowContext(ctx, updateQuery, payslip.PayrollID, payslip.FileName, payslip.FileSize, payslip.PdfData, now, now).
				Scan(&result.ID, &result.PayrollID, &result.FileName, &result.FileSize, &result.PdfData, &result.GeneratedAt, &result.CreatedAt, &result.UpdatedAt)
			if updateErr == nil {
				return &result, nil
			}
			return nil, updateErr
		}
		return nil, err
	}

	return &result, nil
}

func (r *PayslipRepository) GetByID(ctx context.Context, id string) (*models.Payslip, error) {
	query := `
		SELECT id, payroll_id, file_name, file_size, pdf_data, generated_at, created_at, updated_at
		FROM payslips WHERE id = $1
	`

	var payslip models.Payslip
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&payslip.ID, &payslip.PayrollID, &payslip.FileName, &payslip.FileSize, &payslip.PdfData, &payslip.GeneratedAt, &payslip.CreatedAt, &payslip.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &payslip, nil
}

func (r *PayslipRepository) GetByPayrollID(ctx context.Context, payrollID string) (*models.Payslip, error) {
	query := `
		SELECT id, payroll_id, file_name, file_size, pdf_data, generated_at, created_at, updated_at
		FROM payslips WHERE payroll_id = $1
	`

	var payslip models.Payslip
	err := r.db.QueryRowContext(ctx, query, payrollID).
		Scan(&payslip.ID, &payslip.PayrollID, &payslip.FileName, &payslip.FileSize, &payslip.PdfData, &payslip.GeneratedAt, &payslip.CreatedAt, &payslip.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &payslip, nil
}

func (r *PayslipRepository) List(ctx context.Context, limit, offset int) ([]models.Payslip, error) {
	query := `
		SELECT id, payroll_id, file_name, file_size, generated_at, created_at, updated_at
		FROM payslips ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payslips []models.Payslip
	for rows.Next() {
		var p models.Payslip
		if err := rows.Scan(&p.ID, &p.PayrollID, &p.FileName, &p.FileSize, &p.GeneratedAt, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		payslips = append(payslips, p)
	}

	return payslips, nil
}

func (r *PayslipRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM payslips WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func isUniqueViolation(err error) bool {
	pqErr, ok := err.(*pq.Error)
	return ok && pqErr.Code == "23505"
}
