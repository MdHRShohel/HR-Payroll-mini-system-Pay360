package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"pay360.com/backend/models"
)

type LeavesRepository struct {
	DB *sql.DB
}

func NewLeavesRepository(db *sql.DB) *LeavesRepository {
	return &LeavesRepository{DB: db}
}

func (r *LeavesRepository) Create(ctx context.Context, leave *models.Leaves) error {
	if leave.ID == "" {
		leave.ID = uuid.NewString()
	}
	leave.Month = normalizeMonth(leave.Month)

	query := `
		INSERT INTO leaves (id, employee_id, month, paid_leaves, unpaid_leaves, leave_type)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at, updated_at
	`

	return r.DB.QueryRowContext(
		ctx,
		query,
		leave.ID,
		leave.EmployeeID,
		leave.Month,
		leave.PaidLeaves,
		leave.UnpaidLeaves,
		leave.LeaveType,
	).Scan(&leave.CreatedAt, &leave.UpdatedAt)
}

func (r *LeavesRepository) GetByID(ctx context.Context, id string) (*models.Leaves, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT id, employee_id, month, paid_leaves, unpaid_leaves, leave_type, created_at, updated_at
		FROM leaves
		WHERE id = $1
	`, id)

	var leave models.Leaves
	if err := row.Scan(
		&leave.ID,
		&leave.EmployeeID,
		&leave.Month,
		&leave.PaidLeaves,
		&leave.UnpaidLeaves,
		&leave.LeaveType,
		&leave.CreatedAt,
		&leave.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return &leave, nil
}

func (r *LeavesRepository) GetByEmployeeAndMonth(ctx context.Context, employeeID string, month string) (*models.Leaves, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT id, employee_id, month, paid_leaves, unpaid_leaves, leave_type, created_at, updated_at
		FROM leaves
		WHERE employee_id = $1 AND to_char(month, 'YYYY-MM') = $2
	`, employeeID, month)

	var leave models.Leaves
	if err := row.Scan(
		&leave.ID,
		&leave.EmployeeID,
		&leave.Month,
		&leave.PaidLeaves,
		&leave.UnpaidLeaves,
		&leave.LeaveType,
		&leave.CreatedAt,
		&leave.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return &leave, nil
}

func (r *LeavesRepository) Update(ctx context.Context, leave *models.Leaves) error {
	leave.Month = normalizeMonth(leave.Month)

	query := `
		UPDATE leaves
		SET employee_id = $2,
			month = $3,
			paid_leaves = $4,
			unpaid_leaves = $5,
			leave_type = $6,
			updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`

	return r.DB.QueryRowContext(
		ctx,
		query,
		leave.ID,
		leave.EmployeeID,
		leave.Month,
		leave.PaidLeaves,
		leave.UnpaidLeaves,
		leave.LeaveType,
	).Scan(&leave.UpdatedAt)
}

func (r *LeavesRepository) Delete(ctx context.Context, id string) error {
	result, err := r.DB.ExecContext(ctx, `DELETE FROM leaves WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete leave: %w", err)
	}
	if rows, err := result.RowsAffected(); err == nil && rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
