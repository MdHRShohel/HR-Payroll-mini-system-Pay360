package services

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 0.0001
}

func TestCalculatePayroll(t *testing.T) {
	result, err := CalculatePayroll(PayrollCalculationInput{
		BaseSalary:   100000,
		Bonus:        5000,
		Allowance:    2000,
		UnpaidLeaves: 2,
		TaxRate:      0.10,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !almostEqual(result.GrossSalary, 107000) {
		t.Fatalf("expected gross salary 107000, got %f", result.GrossSalary)
	}

	if !almostEqual(result.DailyRate, 3333.3333333333335) {
		t.Fatalf("expected daily rate 3333.3333333333335, got %f", result.DailyRate)
	}

	if !almostEqual(result.UnpaidLeaveDeduction, 6666.666666666667) {
		t.Fatalf("expected unpaid leave deduction 6666.666666666667, got %f", result.UnpaidLeaveDeduction)
	}

	if !almostEqual(result.Tax, 10700) {
		t.Fatalf("expected tax 10700, got %f", result.Tax)
	}

	if !almostEqual(result.NetSalary, 89633.33333333333) {
		t.Fatalf("expected net salary 89633.33333333333, got %f", result.NetSalary)
	}
}

func TestCalculatePayrollWithoutAdjustments(t *testing.T) {
	result, err := CalculatePayroll(PayrollCalculationInput{
		BaseSalary: 30000,
		TaxRate:    0,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !almostEqual(result.GrossSalary, 30000) {
		t.Fatalf("expected gross salary 30000, got %f", result.GrossSalary)
	}

	if !almostEqual(result.NetSalary, 30000) {
		t.Fatalf("expected net salary 30000, got %f", result.NetSalary)
	}
}

func TestCalculatePayrollRejectsInvalidInput(t *testing.T) {
	_, err := CalculatePayroll(PayrollCalculationInput{
		BaseSalary:   10000,
		UnpaidLeaves: -1,
		TaxRate:      0.1,
	})
	if err == nil {
		t.Fatal("expected error for negative unpaid leaves")
	}
}
