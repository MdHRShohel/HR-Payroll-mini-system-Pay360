package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"pay360.com/backend/models"
)

type PayrollItemRepository struct {
	DB *sql.DB
}

func NewPayrollItemRepository(db *sql.DB) *PayrollItemRepository {
	return &PayrollItemRepository{DB: db}
}

func (r *PayrollItemRepository) Create(ctx context.Context, item *models.PayrollItem) error {
	if item.ID == "" {
		item.ID = uuid.NewString()
	}

	query := `
		INSERT INTO payroll_items (id, payroll_id, description, amount, item_type)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at
	`

	return r.DB.QueryRowContext(
		ctx,
		query,
		item.ID,
		item.PayrollID,
		item.Description,
		item.Amount,
		item.ItemType,
	).Scan(&item.CreatedAt)
}

func (r *PayrollItemRepository) ListByPayroll(ctx context.Context, payrollID string) ([]models.PayrollItem, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, payroll_id, description, amount, item_type, created_at
		FROM payroll_items
		WHERE payroll_id = $1
		ORDER BY created_at ASC
	`, payrollID)
	if err != nil {
		return nil, fmt.Errorf("list payroll items: %w", err)
	}
	defer rows.Close()

	items := make([]models.PayrollItem, 0)
	for rows.Next() {
		var item models.PayrollItem
		if err := rows.Scan(
			&item.ID,
			&item.PayrollID,
			&item.Description,
			&item.Amount,
			&item.ItemType,
			&item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan payroll item: %w", err)
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *PayrollItemRepository) DeleteByPayroll(ctx context.Context, payrollID string) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM payroll_items WHERE payroll_id = $1`, payrollID)
	if err != nil {
		return fmt.Errorf("delete payroll items: %w", err)
	}

	return nil
}
