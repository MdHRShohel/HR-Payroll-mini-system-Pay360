package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"pay360.com/backend/models"
	"pay360.com/backend/repository"
)

type PayrollService struct {
	employees    *repository.EmployeeRepository
	attendance   *repository.AttendanceRepository
	leaves       *repository.LeavesRepository
	payrolls     *repository.PayrollRepository
	payrollItems *repository.PayrollItemRepository
}

type PayrollGenerationRequest struct {
	Month                string
	TaxRate              float64
	Bonus                float64
	Allowance            float64
	FestivalBonusPercent float64
}

type PayrollGenerationSummary struct {
	Month     string `json:"month"`
	Processed int    `json:"processed"`
	Skipped   int    `json:"skipped"`
}

func NewPayrollService(
	employees *repository.EmployeeRepository,
	attendance *repository.AttendanceRepository,
	leaves *repository.LeavesRepository,
	payrolls *repository.PayrollRepository,
	payrollItems *repository.PayrollItemRepository,
) *PayrollService {
	return &PayrollService{
		employees:    employees,
		attendance:   attendance,
		leaves:       leaves,
		payrolls:     payrolls,
		payrollItems: payrollItems,
	}
}

func (s *PayrollService) GenerateMonthlyPayroll(ctx context.Context, req PayrollGenerationRequest) (*PayrollGenerationSummary, error) {
	month, err := time.Parse("2006-01", req.Month)
	if err != nil {
		return nil, fmt.Errorf("month must be in YYYY-MM format")
	}
	month = time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)

	employees, err := s.employees.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list employees: %w", err)
	}

	summary := &PayrollGenerationSummary{Month: req.Month}
	for _, employee := range employees {
		if employee.Status != "active" {
			summary.Skipped++
			continue
		}

		unpaidLeaves := 0
		workingDays := 30
		if attendanceRecord, err := s.attendance.GetByEmployeeAndMonth(ctx, employee.ID, req.Month); err == nil {
			workingDays = attendanceRecord.WorkingDays
		} else if !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("get attendance record for employee %s: %w", employee.ID, err)
		}

		if leave, err := s.leaves.GetByEmployeeAndMonth(ctx, employee.ID, req.Month); err == nil {
			unpaidLeaves = leave.UnpaidLeaves
		} else if !errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("get leave record for employee %s: %w", employee.ID, err)
		}

		baseGross := employee.BaseSalary + req.Bonus + req.Allowance
		festivalBonusAmount := baseGross * (req.FestivalBonusPercent / 100)
		totalBonus := req.Bonus + festivalBonusAmount

		calc, err := CalculatePayroll(PayrollCalculationInput{
			BaseSalary:   employee.BaseSalary,
			Bonus:        totalBonus,
			Allowance:    req.Allowance,
			UnpaidLeaves: unpaidLeaves,
			TaxRate:      req.TaxRate,
		})
		if err != nil {
			return nil, fmt.Errorf("calculate payroll for employee %s: %w", employee.ID, err)
		}

		attendanceShortfallDays := 30 - workingDays - unpaidLeaves
		if attendanceShortfallDays < 0 {
			attendanceShortfallDays = 0
		}
		attendanceShortfallDeduction := float64(attendanceShortfallDays) * calc.DailyRate

		payroll := &models.Payroll{
			EmployeeID:      employee.ID,
			Month:           month,
			BaseSalary:      employee.BaseSalary,
			GrossSalary:     calc.GrossSalary,
			TotalDeductions: calc.UnpaidLeaveDeduction + attendanceShortfallDeduction + calc.Tax,
			NetSalary:       calc.GrossSalary - (calc.UnpaidLeaveDeduction + attendanceShortfallDeduction + calc.Tax),
			Status:          "draft",
		}

		if err := s.payrolls.Create(ctx, payroll); err != nil {
			return nil, fmt.Errorf("create payroll for employee %s: %w", employee.ID, err)
		}

		if err := s.payrollItems.DeleteByPayroll(ctx, payroll.ID); err != nil {
			return nil, fmt.Errorf("clear payroll items for employee %s: %w", employee.ID, err)
		}

		if req.Bonus > 0 {
			if err := s.payrollItems.Create(ctx, &models.PayrollItem{
				PayrollID:   payroll.ID,
				Description: "Special bonus",
				Amount:      req.Bonus,
				ItemType:    "bonus",
			}); err != nil {
				return nil, fmt.Errorf("create bonus item for employee %s: %w", employee.ID, err)
			}
		}

		if festivalBonusAmount > 0 {
			if err := s.payrollItems.Create(ctx, &models.PayrollItem{
				PayrollID:   payroll.ID,
				Description: "Festival bonus",
				Amount:      festivalBonusAmount,
				ItemType:    "bonus",
			}); err != nil {
				return nil, fmt.Errorf("create festival bonus item for employee %s: %w", employee.ID, err)
			}
		}

		if req.Allowance > 0 {
			if err := s.payrollItems.Create(ctx, &models.PayrollItem{
				PayrollID:   payroll.ID,
				Description: "One-time allowance",
				Amount:      req.Allowance,
				ItemType:    "allowance",
			}); err != nil {
				return nil, fmt.Errorf("create allowance item for employee %s: %w", employee.ID, err)
			}
		}

		if calc.UnpaidLeaveDeduction > 0 {
			if err := s.payrollItems.Create(ctx, &models.PayrollItem{
				PayrollID:   payroll.ID,
				Description: "Unpaid leave deduction",
				Amount:      calc.UnpaidLeaveDeduction,
				ItemType:    "deduction",
			}); err != nil {
				return nil, fmt.Errorf("create deduction item for employee %s: %w", employee.ID, err)
			}
		}

		if attendanceShortfallDeduction > 0 {
			if err := s.payrollItems.Create(ctx, &models.PayrollItem{
				PayrollID:   payroll.ID,
				Description: "Attendance shortfall deduction",
				Amount:      attendanceShortfallDeduction,
				ItemType:    "deduction",
			}); err != nil {
				return nil, fmt.Errorf("create attendance deduction item for employee %s: %w", employee.ID, err)
			}
		}

		if calc.Tax > 0 {
			if err := s.payrollItems.Create(ctx, &models.PayrollItem{
				PayrollID:   payroll.ID,
				Description: "Flat tax",
				Amount:      calc.Tax,
				ItemType:    "tax",
			}); err != nil {
				return nil, fmt.Errorf("create tax item for employee %s: %w", employee.ID, err)
			}
		}

		summary.Processed++
	}

	return summary, nil
}

func (s *PayrollService) GetPayrollByID(ctx context.Context, id string) (*models.Payroll, []models.PayrollItem, error) {
	payroll, err := s.payrolls.GetByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	items, err := s.payrollItems.ListByPayroll(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	return payroll, items, nil
}

func (s *PayrollService) GetPayrollByMonth(ctx context.Context, month string) ([]models.Payroll, error) {
	return s.payrolls.ListByMonth(ctx, month)
}

func (s *PayrollService) GetPayrollByEmployee(ctx context.Context, employeeID string) ([]models.Payroll, error) {
	return s.payrolls.ListByEmployee(ctx, employeeID)
}

func (s *PayrollService) GetEmployeeByID(ctx context.Context, employeeID string) (*models.Employee, error) {
	return s.employees.GetByID(ctx, employeeID)
}

func (s *PayrollService) UpdatePayrollStatus(ctx context.Context, id, status string) error {
	status = strings.ToLower(strings.TrimSpace(status))
	switch status {
	case "draft", "approved", "paid":
	default:
		return fmt.Errorf("status must be one of: draft, approved, paid")
	}

	return s.payrolls.UpdateStatus(ctx, id, status)
}
