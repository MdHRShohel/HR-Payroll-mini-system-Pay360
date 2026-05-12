package utils

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// Payroll calculation functions

// CalculateDailyRate calculates the daily rate from monthly salary
func CalculateDailyRate(monthlySalary float64) float64 {
	return monthlySalary / 30.0
}

// CalculateUnpaidLeaveDeduction calculates deduction for unpaid leaves
func CalculateUnpaidLeaveDeduction(unpaidLeaves int, dailyRate float64) float64 {
	return float64(unpaidLeaves) * dailyRate
}

// CalculateTax calculates income tax (10% for now, can be customized)
func CalculateTax(grossSalary float64) float64 {
	return grossSalary * 0.10
}

// CalculateNetSalary calculates net salary
// NetSalary = GrossSalary - (UnpaidLeaveDeduction + Tax)
func CalculateNetSalary(grossSalary, unpaidLeaveDeduction, tax float64) float64 {
	return grossSalary - unpaidLeaveDeduction - tax
}

// ErrorResponse returns a standardized error response
func ErrorResponse(message, details string) gin.H {
	return gin.H{
		"error":   message,
		"details": details,
	}
}

// SuccessResponse returns a standardized success response
func SuccessResponse(message string, data interface{}) gin.H {
	return gin.H{
		"message": message,
		"data":    data,
	}
}

// GetPaginationParams extracts pagination parameters from request
func GetPaginationParams(c *gin.Context) (limit, offset int) {
	limit = 10
	offset = 0

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	return
}
