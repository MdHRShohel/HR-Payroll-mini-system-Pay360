package services

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/google/uuid"

	"pay360.com/backend/models"
	"pay360.com/backend/repository"
)

type PayslipService struct {
	payrollRepo     *repository.PayrollRepository
	payrollItemRepo *repository.PayrollItemRepository
	employeeRepo    *repository.EmployeeRepository
	payslipRepo     *repository.PayslipRepository
}

func NewPayslipService(
	payrollRepo *repository.PayrollRepository,
	payrollItemRepo *repository.PayrollItemRepository,
	employeeRepo *repository.EmployeeRepository,
	payslipRepo *repository.PayslipRepository,
) *PayslipService {
	return &PayslipService{
		payrollRepo:     payrollRepo,
		payrollItemRepo: payrollItemRepo,
		employeeRepo:    employeeRepo,
		payslipRepo:     payslipRepo,
	}
}

func (s *PayslipService) GeneratePayslip(ctx context.Context, payrollID string) (*models.Payslip, error) {
	payroll, err := s.payrollRepo.GetByID(ctx, payrollID)
	if err != nil {
		return nil, fmt.Errorf("payroll not found: %w", err)
	}

	employee, err := s.employeeRepo.GetByID(ctx, payroll.EmployeeID)
	if err != nil {
		return nil, fmt.Errorf("employee not found: %w", err)
	}

	items, err := s.payrollItemRepo.ListByPayroll(ctx, payrollID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch payroll items: %w", err)
	}

	pdfBytes, err := buildPayslipPDF(payroll, employee, items)
	if err != nil {
		return nil, err
	}

	fileName := fmt.Sprintf("payslip_%s_%s.pdf", employee.ID, payroll.Month.Format("2006-01"))
	payslip := &models.Payslip{
		ID:        uuid.New().String(),
		PayrollID: payrollID,
		FileName:  fileName,
		FileSize:  int64(len(pdfBytes)),
		PdfData:   pdfBytes,
	}

	return s.payslipRepo.Create(ctx, payslip)
}

func (s *PayslipService) GetPayslip(ctx context.Context, payslipID string) (*models.PayslipDetail, error) {
	payslip, err := s.payslipRepo.GetByID(ctx, payslipID)
	if err != nil {
		return nil, err
	}

	payroll, err := s.payrollRepo.GetByID(ctx, payslip.PayrollID)
	if err != nil {
		return nil, err
	}

	employee, err := s.employeeRepo.GetByID(ctx, payroll.EmployeeID)
	if err != nil {
		return nil, err
	}

	items, err := s.payrollItemRepo.ListByPayroll(ctx, payslip.PayrollID)
	if err != nil {
		items = []models.PayrollItem{}
	}

	if len(payslip.PdfData) == 0 {
		pdfBytes, buildErr := buildPayslipPDF(payroll, employee, items)
		if buildErr != nil {
			return nil, buildErr
		}
		payslip.PdfData = pdfBytes
		payslip.FileSize = int64(len(pdfBytes))
		if payslip.FileName == "" {
			payslip.FileName = fmt.Sprintf("payslip_%s_%s.pdf", employee.ID, payroll.Month.Format("2006-01"))
		}
	}

	return &models.PayslipDetail{
		Payslip:  payslip,
		Payroll:  payroll,
		Employee: employee,
		Items:    items,
	}, nil
}

func (s *PayslipService) ListPayslips(ctx context.Context, limit, offset int) ([]models.Payslip, error) {
	return s.payslipRepo.List(ctx, limit, offset)
}

func buildPayslipPDF(payroll *models.Payroll, employee *models.Employee, items []models.PayrollItem) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(14, 14, 14)
	pdf.SetAutoPageBreak(true, 14)
	pdf.AddPage()

	type lineItem struct {
		label  string
		amount float64
	}

	earningItems := []lineItem{{label: "Base Salary", amount: payroll.BaseSalary}}
	deductionItems := make([]lineItem, 0)

	for _, item := range items {
		label := strings.TrimSpace(item.Description)
		if label == "" {
			itemType := strings.TrimSpace(item.ItemType)
			if itemType == "" {
				label = "Item"
			} else {
				label = strings.ToUpper(itemType[:1]) + itemType[1:]
			}
		}

		switch item.ItemType {
		case "bonus", "allowance":
			earningItems = append(earningItems, lineItem{label: label, amount: item.Amount})
		case "deduction", "tax":
			deductionItems = append(deductionItems, lineItem{label: label, amount: item.Amount})
		}
	}

	earningsTotal := 0.0
	for _, item := range earningItems {
		earningsTotal += item.amount
	}

	deductionsTotal := 0.0
	for _, item := range deductionItems {
		deductionsTotal += item.amount
	}

	if payroll.TotalDeductions > deductionsTotal {
		deductionItems = append(deductionItems, lineItem{
			label:  "Other Deductions",
			amount: payroll.TotalDeductions - deductionsTotal,
		})
		deductionsTotal = payroll.TotalDeductions
	}

	pdf.SetFillColor(17, 24, 39)
	pdf.Rect(14, 14, 182, 28, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 18)
	pdf.SetXY(18, 21)
	pdf.Cell(0, 6, "PAY360")
	pdf.SetFont("Arial", "B", 12)
	pdf.SetXY(18, 29)
	pdf.Cell(0, 5, "Salary Payslip")

	pdf.SetFont("Arial", "", 9)
	pdf.SetXY(132, 21)
	pdf.CellFormat(60, 5, "Pay Period", "", 2, "R", false, 0, "")
	pdf.SetFont("Arial", "B", 11)
	pdf.CellFormat(60, 6, payroll.Month.Format("January 2006"), "", 0, "R", false, 0, "")

	pdf.SetTextColor(0, 0, 0)
	pdf.SetY(48)
	pdf.SetDrawColor(203, 213, 225)
	pdf.SetFillColor(248, 250, 252)
	pdf.Rect(14, 48, 88, 26, "DF")
	pdf.Rect(108, 48, 88, 26, "DF")

	pdf.SetFont("Arial", "B", 10)
	pdf.SetXY(18, 52)
	pdf.Cell(0, 5, "Employee Details")
	pdf.SetXY(112, 52)
	pdf.Cell(0, 5, "Payroll Details")

	pdf.SetFont("Arial", "", 9)
	pdf.SetXY(18, 58)
	pdf.Cell(0, 5, fmt.Sprintf("Name: %s", employee.Name))
	pdf.SetXY(18, 63)
	pdf.Cell(0, 5, fmt.Sprintf("Designation: %s", employee.Designation))
	pdf.SetXY(18, 68)
	pdf.Cell(0, 5, fmt.Sprintf("Department: %s", employee.Department))

	pdf.SetXY(112, 58)
	pdf.Cell(0, 5, fmt.Sprintf("Employee ID: %s", employee.ID))
	pdf.SetXY(112, 63)
	pdf.Cell(0, 5, fmt.Sprintf("Status: %s", strings.ToUpper(payroll.Status)))
	pdf.SetXY(112, 68)
	pdf.Cell(0, 5, fmt.Sprintf("Generated: %s", time.Now().Format("2006-01-02 15:04")))

	pdf.SetY(82)
	pdf.SetFont("Arial", "B", 11)
	pdf.Cell(0, 6, "Earnings")
	pdf.Ln(7)

	pdf.SetFillColor(30, 64, 175)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(130, 7, "Description", "1", 0, "", true, 0, "")
	pdf.CellFormat(52, 7, "Amount", "1", 1, "R", true, 0, "")

	pdf.SetTextColor(0, 0, 0)
	pdf.SetFont("Arial", "", 10)
	pdf.SetFillColor(255, 255, 255)
	for _, item := range earningItems {
		pdf.CellFormat(130, 7, item.label, "1", 0, "", false, 0, "")
		pdf.CellFormat(52, 7, formatBDT(item.amount), "1", 1, "R", false, 0, "")
	}
	pdf.SetFont("Arial", "B", 10)
	pdf.SetFillColor(239, 246, 255)
	pdf.CellFormat(130, 7, "Total Earnings", "1", 0, "", true, 0, "")
	pdf.CellFormat(52, 7, formatBDT(earningsTotal), "1", 1, "R", true, 0, "")

	pdf.Ln(6)
	pdf.SetFont("Arial", "B", 11)
	pdf.Cell(0, 6, "Deductions")
	pdf.Ln(7)

	pdf.SetFillColor(153, 27, 27)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(130, 7, "Description", "1", 0, "", true, 0, "")
	pdf.CellFormat(52, 7, "Amount", "1", 1, "R", true, 0, "")

	pdf.SetTextColor(0, 0, 0)
	pdf.SetFont("Arial", "", 10)
	if len(deductionItems) == 0 {
		pdf.CellFormat(130, 7, "No deductions", "1", 0, "", false, 0, "")
		pdf.CellFormat(52, 7, formatBDT(0), "1", 1, "R", false, 0, "")
	} else {
		for _, item := range deductionItems {
			pdf.CellFormat(130, 7, item.label, "1", 0, "", false, 0, "")
			pdf.CellFormat(52, 7, formatBDT(item.amount), "1", 1, "R", false, 0, "")
		}
	}
	pdf.SetFont("Arial", "B", 10)
	pdf.SetFillColor(254, 242, 242)
	pdf.CellFormat(130, 7, "Total Deductions", "1", 0, "", true, 0, "")
	pdf.CellFormat(52, 7, formatBDT(payroll.TotalDeductions), "1", 1, "R", true, 0, "")

	pdf.Ln(8)
	pdf.SetFillColor(22, 163, 74)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(130, 10, "Net Pay", "1", 0, "L", true, 0, "")
	pdf.CellFormat(52, 10, formatBDT(payroll.NetSalary), "1", 1, "R", true, 0, "")

	pdf.SetTextColor(100, 116, 139)
	pdf.SetFont("Arial", "", 8)
	pdf.Ln(6)
	pdf.MultiCell(0, 4.5, "This document is system generated by Pay360 and is valid without signature or seal.", "", "L", false)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %w", err)
	}

	return buf.Bytes(), nil
}

func formatBDT(amount float64) string {
	raw := fmt.Sprintf("%.2f", amount)
	parts := strings.Split(raw, ".")
	intPart := parts[0]
	sign := ""
	if strings.HasPrefix(intPart, "-") {
		sign = "-"
		intPart = strings.TrimPrefix(intPart, "-")
	}

	for i := len(intPart) - 3; i > 0; i -= 3 {
		intPart = intPart[:i] + "," + intPart[i:]
	}

	return fmt.Sprintf("%sBDT %s.%s", sign, intPart, parts[1])
}
