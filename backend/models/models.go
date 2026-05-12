package models

import "time"

type Employee struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name" binding:"required"`
	Designation string    `json:"designation" db:"designation" binding:"required"`
	Department  string    `json:"department" db:"department" binding:"required"`
	JoiningDate time.Time `json:"joining_date" db:"joining_date" binding:"required"`
	BaseSalary  float64   `json:"base_salary" db:"base_salary" binding:"required,gt=0"`
	Status      string    `json:"status" db:"status" binding:"required,oneof=active inactive resigned"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type Attendance struct {
	ID          string    `json:"id" db:"id"`
	EmployeeID  string    `json:"employee_id" db:"employee_id" binding:"required"`
	Month       time.Time `json:"month" db:"month" binding:"required"`
	WorkingDays int       `json:"working_days" db:"working_days" binding:"required,min=0,max=31"`
	Status      string    `json:"status" db:"status" binding:"required,oneof=present absent leave"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type Leaves struct {
	ID           string    `json:"id" db:"id"`
	EmployeeID   string    `json:"employee_id" db:"employee_id" binding:"required"`
	Month        time.Time `json:"month" db:"month" binding:"required"`
	PaidLeaves   int       `json:"paid_leaves" db:"paid_leaves" binding:"min=0"`
	UnpaidLeaves int       `json:"unpaid_leaves" db:"unpaid_leaves" binding:"min=0"`
	LeaveType    string    `json:"leave_type" db:"leave_type"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type Payroll struct {
	ID              string    `json:"id" db:"id"`
	EmployeeID      string    `json:"employee_id" db:"employee_id" binding:"required"`
	Month           time.Time `json:"month" db:"month" binding:"required"`
	BaseSalary      float64   `json:"base_salary" db:"base_salary"`
	GrossSalary     float64   `json:"gross_salary" db:"gross_salary"`
	TotalDeductions float64   `json:"total_deductions" db:"total_deductions"`
	NetSalary       float64   `json:"net_salary" db:"net_salary"`
	Status          string    `json:"status" db:"status" binding:"required,oneof=draft approved paid"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

type PayrollItem struct {
	ID          string    `json:"id" db:"id"`
	PayrollID   string    `json:"payroll_id" db:"payroll_id" binding:"required"`
	Description string    `json:"description" db:"description" binding:"required"`
	Amount      float64   `json:"amount" db:"amount" binding:"required"`
	ItemType    string    `json:"item_type" db:"item_type" binding:"required,oneof=bonus allowance deduction tax"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type User struct {
	ID           string    `json:"id" db:"id"`
	Email        string    `json:"email" db:"email" binding:"required,email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	Role         string    `json:"role" db:"role" binding:"required,oneof=admin hr employee"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}
