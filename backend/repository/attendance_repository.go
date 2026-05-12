package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"pay360.com/backend/models"
)

type AttendanceRepository struct {
	DB *sql.DB
}

func NewAttendanceRepository(db *sql.DB) *AttendanceRepository {
	return &AttendanceRepository{DB: db}
}

func (r *AttendanceRepository) Create(ctx context.Context, attendance *models.Attendance) error {
	if attendance.ID == "" {
		attendance.ID = uuid.NewString()
	}
	attendance.Month = normalizeMonth(attendance.Month)

	query := `
		INSERT INTO attendance (id, employee_id, month, working_days, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at, updated_at
	`

	return r.DB.QueryRowContext(
		ctx,
		query,
		attendance.ID,
		attendance.EmployeeID,
		attendance.Month,
		attendance.WorkingDays,
		attendance.Status,
	).Scan(&attendance.CreatedAt, &attendance.UpdatedAt)
}

func (r *AttendanceRepository) GetByID(ctx context.Context, id string) (*models.Attendance, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT id, employee_id, month, working_days, status, created_at, updated_at
		FROM attendance
		WHERE id = $1
	`, id)

	var attendance models.Attendance
	if err := row.Scan(
		&attendance.ID,
		&attendance.EmployeeID,
		&attendance.Month,
		&attendance.WorkingDays,
		&attendance.Status,
		&attendance.CreatedAt,
		&attendance.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return &attendance, nil
}

func (r *AttendanceRepository) GetByEmployeeAndMonth(ctx context.Context, employeeID string, month string) (*models.Attendance, error) {
	row := r.DB.QueryRowContext(ctx, `
		SELECT id, employee_id, month, working_days, status, created_at, updated_at
		FROM attendance
		WHERE employee_id = $1 AND to_char(month, 'YYYY-MM') = $2
	`, employeeID, month)

	var attendance models.Attendance
	if err := row.Scan(
		&attendance.ID,
		&attendance.EmployeeID,
		&attendance.Month,
		&attendance.WorkingDays,
		&attendance.Status,
		&attendance.CreatedAt,
		&attendance.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return &attendance, nil
}

func (r *AttendanceRepository) Update(ctx context.Context, attendance *models.Attendance) error {
	attendance.Month = normalizeMonth(attendance.Month)

	query := `
		UPDATE attendance
		SET employee_id = $2,
			month = $3,
			working_days = $4,
			status = $5,
			updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`

	return r.DB.QueryRowContext(
		ctx,
		query,
		attendance.ID,
		attendance.EmployeeID,
		attendance.Month,
		attendance.WorkingDays,
		attendance.Status,
	).Scan(&attendance.UpdatedAt)
}

func (r *AttendanceRepository) Delete(ctx context.Context, id string) error {
	result, err := r.DB.ExecContext(ctx, `DELETE FROM attendance WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete attendance: %w", err)
	}
	if rows, err := result.RowsAffected(); err == nil && rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
