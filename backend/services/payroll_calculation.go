package services

import "fmt"

const defaultWorkingDaysPerMonth = 30.0

type PayrollCalculationInput struct {
	BaseSalary   float64
	Bonus        float64
	Allowance    float64
	UnpaidLeaves int
	TaxRate      float64
}

type PayrollCalculationResult struct {
	BaseSalary           float64
	Bonus                float64
	Allowance            float64
	GrossSalary          float64
	DailyRate            float64
	UnpaidLeaveDeduction float64
	Tax                  float64
	NetSalary            float64
}

func CalculatePayroll(input PayrollCalculationInput) (PayrollCalculationResult, error) {
	switch {
	case input.BaseSalary <= 0:
		return PayrollCalculationResult{}, fmt.Errorf("base salary must be greater than zero")
	case input.Bonus < 0:
		return PayrollCalculationResult{}, fmt.Errorf("bonus cannot be negative")
	case input.Allowance < 0:
		return PayrollCalculationResult{}, fmt.Errorf("allowance cannot be negative")
	case input.UnpaidLeaves < 0:
		return PayrollCalculationResult{}, fmt.Errorf("unpaid leaves cannot be negative")
	case input.TaxRate < 0 || input.TaxRate > 1:
		return PayrollCalculationResult{}, fmt.Errorf("tax rate must be between 0 and 1")
	}

	dailyRate := input.BaseSalary / defaultWorkingDaysPerMonth
	grossSalary := input.BaseSalary + input.Bonus + input.Allowance
	unpaidLeaveDeduction := float64(input.UnpaidLeaves) * dailyRate
	tax := grossSalary * input.TaxRate
	netSalary := grossSalary - unpaidLeaveDeduction - tax

	return PayrollCalculationResult{
		BaseSalary:           input.BaseSalary,
		Bonus:                input.Bonus,
		Allowance:            input.Allowance,
		GrossSalary:          grossSalary,
		DailyRate:            dailyRate,
		UnpaidLeaveDeduction: unpaidLeaveDeduction,
		Tax:                  tax,
		NetSalary:            netSalary,
	}, nil
}
