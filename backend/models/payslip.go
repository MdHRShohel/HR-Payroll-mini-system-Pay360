package models

import (
	"time"
)

type Payslip struct {
	ID        string         `json:"id"`
	PayrollID string         `json:"payroll_id"`
	FileName  string         `json:"file_name"`
	FileSize  int64          `json:"file_size"`
	PdfData   []byte         `json:"-"`
	GeneratedAt time.Time    `json:"generated_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type PayslipDetail struct {
	Payslip   *Payslip          `json:"payslip"`
	Payroll   *Payroll          `json:"payroll"`
	Employee  *Employee         `json:"employee"`
	Items     []PayrollItem     `json:"items"`
}

type CreatePayslipRequest struct {
	PayrollID string `json:"payroll_id" binding:"required"`
}
