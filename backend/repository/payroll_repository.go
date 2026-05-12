package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"pay360.com/backend/models"
)

type PayrollRepository struct {
	DB *sql.DB
}

func NewPayrollRepository(db *sql.DB) *PayrollRepository {
	return &PayrollRepository{DB: db}
}

func (r *PayrollRepository) Create(ctx context.Context, payroll *models.Payroll) error {
	if payroll.ID == "" {
		payroll.ID = uuid.NewString()
	}
	payroll.Month = normalizeMonth(payroll.Month)

	query := `
		INSERT INTO payroll (id, employee_id, month, base_salary, gross_salary, total_deductions, net_salary, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (employee_id, month) DO UPDATE
		SET base_salary = EXCLUDED.base_salary,
			gross_salary = EXCLUDED.gross_salary,
			total_deductions = EXCLUDED.total_deductions,
			net_salary = EXCLUDED.net_salary,
			status = EXCLUDED.status,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`

	return r.DB.QueryRowContext(
		ctx,
		query,
		payroll.ID,
		payroll.EmployeeID,
		payroll.Month,
		payroll.BaseSalary,
		payroll.GrossSalary,
		payroll.TotalDeductions,
		payroll.NetSalary,
		payroll.Status,
	).Scan(&payroll.ID, &payroll.CreatedAt, &payroll.UpdatedAt)
}

func (r *PayrollRepository) GetByID(ctx context.Context, id string) (*models.Payroll, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT id, employee_id, month, base_salary, gross_salary, total_deductions, net_salary, status, created_at, updated_at
		FROM payroll
		WHERE id = $1
	`, id)

	var payroll models.Payroll
	if err := row.Scan(
		&payroll.ID,
		&payroll.EmployeeID,
		&payroll.Month,
		&payroll.BaseSalary,
		&payroll.GrossSalary,
		&payroll.TotalDeductions,
		&payroll.NetSalary,
		&payroll.Status,
		&payroll.CreatedAt,
		&payroll.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return &payroll, nil
}

func (r *PayrollRepository) ListByEmployee(ctx context.Context, employeeID string) ([]models.Payroll, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, employee_id, month, base_salary, gross_salary, total_deductions, net_salary, status, created_at, updated_at
		FROM payroll
		WHERE employee_id = $1
		ORDER BY month DESC
	`, employeeID)
	if err != nil {
		return nil, fmt.Errorf("list payroll by employee: %w", err)
	}
	defer rows.Close()

	items := make([]models.Payroll, 0)
	for rows.Next() {
		var payroll models.Payroll
		if err := rows.Scan(
			&payroll.ID,
			&payroll.EmployeeID,
			&payroll.Month,
			&payroll.BaseSalary,
			&payroll.GrossSalary,
			&payroll.TotalDeductions,
			&payroll.NetSalary,
			&payroll.Status,
			&payroll.CreatedAt,
			&payroll.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan payroll: %w", err)
		}
		items = append(items, payroll)
	}

	return items, rows.Err()
}

func (r *PayrollRepository) ListByMonth(ctx context.Context, month string) ([]models.Payroll, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, employee_id, month, base_salary, gross_salary, total_deductions, net_salary, status, created_at, updated_at
		FROM payroll
		WHERE to_char(month, 'YYYY-MM') = $1
		ORDER BY employee_id
	`, month)
	if err != nil {
		return nil, fmt.Errorf("list payroll by month: %w", err)
	}
	defer rows.Close()

	items := make([]models.Payroll, 0)
	for rows.Next() {
		var payroll models.Payroll
		if err := rows.Scan(
			&payroll.ID,
			&payroll.EmployeeID,
			&payroll.Month,
			&payroll.BaseSalary,
			&payroll.GrossSalary,
			&payroll.TotalDeductions,
			&payroll.NetSalary,
			&payroll.Status,
			&payroll.CreatedAt,
			&payroll.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan payroll: %w", err)
		}
		items = append(items, payroll)
	}

	return items, rows.Err()
}

func (r *PayrollRepository) UpdateStatus(ctx context.Context, id, status string) error {
	result, err := r.DB.ExecContext(ctx, `
		UPDATE payroll
		SET status = $2,
			updated_at = NOW()
		WHERE id = $1
	`, id, status)
	if err != nil {
		return fmt.Errorf("update payroll status: %w", err)
	}
	if rows, err := result.RowsAffected(); err == nil && rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
