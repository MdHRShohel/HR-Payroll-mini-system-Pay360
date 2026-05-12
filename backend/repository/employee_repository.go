package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"pay360.com/backend/models"
)

type EmployeeRepository struct {
	DB *sql.DB
}

func NewEmployeeRepository(db *sql.DB) *EmployeeRepository {
	return &EmployeeRepository{DB: db}
}

func (r *EmployeeRepository) Create(ctx context.Context, employee *models.Employee) error {
	if employee.ID == "" {
		employee.ID = uuid.NewString()
	}

	query := `
		INSERT INTO employees (id, name, designation, department, joining_date, base_salary, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at, updated_at
	`

	return r.DB.QueryRowContext(
		ctx,
		query,
		employee.ID,
		employee.Name,
		employee.Designation,
		employee.Department,
		employee.JoiningDate,
		employee.BaseSalary,
		employee.Status,
	).Scan(&employee.CreatedAt, &employee.UpdatedAt)
}

func (r *EmployeeRepository) List(ctx context.Context) ([]models.Employee, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, name, designation, department, joining_date, base_salary, status, created_at, updated_at
		FROM employees
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list employees: %w", err)
	}
	defer rows.Close()

	employees := make([]models.Employee, 0)
	for rows.Next() {
		var employee models.Employee
		if err := rows.Scan(
			&employee.ID,
			&employee.Name,
			&employee.Designation,
			&employee.Department,
			&employee.JoiningDate,
			&employee.BaseSalary,
			&employee.Status,
			&employee.CreatedAt,
			&employee.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan employee: %w", err)
		}
		employees = append(employees, employee)
	}

	return employees, rows.Err()
}

func (r *EmployeeRepository) GetByID(ctx context.Context, id string) (*models.Employee, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT id, name, designation, department, joining_date, base_salary, status, created_at, updated_at
		FROM employees
		WHERE id = $1
	`, id)

	var employee models.Employee
	if err := row.Scan(
		&employee.ID,
		&employee.Name,
		&employee.Designation,
		&employee.Department,
		&employee.JoiningDate,
		&employee.BaseSalary,
		&employee.Status,
		&employee.CreatedAt,
		&employee.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return &employee, nil
}

func (r *EmployeeRepository) Update(ctx context.Context, employee *models.Employee) error {
	query := `
		UPDATE employees
		SET name = $2,
			designation = $3,
			department = $4,
			joining_date = $5,
			base_salary = $6,
			status = $7,
			updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`

	return r.DB.QueryRowContext(
		ctx,
		query,
		employee.ID,
		employee.Name,
		employee.Designation,
		employee.Department,
		employee.JoiningDate,
		employee.BaseSalary,
		employee.Status,
	).Scan(&employee.UpdatedAt)
}

func (r *EmployeeRepository) Delete(ctx context.Context, id string) error {
	result, err := r.DB.ExecContext(ctx, `DELETE FROM employees WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete employee: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete employee rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func normalizeMonth(month time.Time) time.Time {
	return time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
}
