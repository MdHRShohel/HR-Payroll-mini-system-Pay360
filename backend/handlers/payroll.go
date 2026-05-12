package handlers

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"pay360.com/backend/models"
	"pay360.com/backend/services"
)

type PayrollHandler struct {
	service *services.PayrollService
	cache   *services.CacheService
}

type payrollGenerateRequest struct {
	Month                string  `json:"month" binding:"required"`
	TaxRate              float64 `json:"tax_rate"`
	Bonus                float64 `json:"bonus"`
	Allowance            float64 `json:"allowance"`
	FestivalBonusPercent float64 `json:"festival_bonus_percent"`
}

type payrollDetailResponse struct {
	Payroll *models.Payroll      `json:"payroll"`
	Items   []models.PayrollItem `json:"items"`
}

type payrollStatusUpdateRequest struct {
	Status string `json:"status" binding:"required"`
}

func NewPayrollHandler(service *services.PayrollService, cache *services.CacheService) *PayrollHandler {
	return &PayrollHandler{service: service, cache: cache}
}

func RegisterPayrollRoutes(group *gin.RouterGroup, handler *PayrollHandler) {
	group.POST("/payroll/generate", handler.GeneratePayroll)
	group.GET("/payroll/:id", handler.GetPayroll)
	group.PUT("/payroll/:id/status", handler.UpdatePayrollStatus)
	group.PATCH("/payroll/:id/status", handler.UpdatePayrollStatus)
	group.PUT("/payroll/status/:id", handler.UpdatePayrollStatus)
	group.PATCH("/payroll/status/:id", handler.UpdatePayrollStatus)
	group.GET("/payroll/month/:month", handler.GetPayrollByMonth)
	group.GET("/payroll/employee/:employee_id", handler.GetPayrollByEmployee)
	group.GET("/payroll/export/:month", handler.ExportPayrollCSV)
}

func (h *PayrollHandler) GeneratePayroll(c *gin.Context) {
	var req payrollGenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.TaxRate == 0 {
		req.TaxRate = 0.10
	}
	if req.FestivalBonusPercent < 0 || req.FestivalBonusPercent > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "festival_bonus_percent must be between 0 and 100"})
		return
	}

	if h.cache != nil {
		if err := h.cache.InvalidatePayrollCache(c.Request.Context()); err != nil {
			log.Printf("failed to invalidate payroll cache before generation for month %s: %v", req.Month, err)
		}
	}

	go func(request payrollGenerateRequest) {
		if _, err := h.service.GenerateMonthlyPayroll(context.Background(), services.PayrollGenerationRequest{
			Month:                request.Month,
			TaxRate:              request.TaxRate,
			Bonus:                request.Bonus,
			Allowance:            request.Allowance,
			FestivalBonusPercent: request.FestivalBonusPercent,
		}); err != nil {
			log.Printf("payroll generation failed for month %s: %v", request.Month, err)
			return
		}
	}(req)

	c.JSON(http.StatusAccepted, gin.H{
		"message": "payroll generation started",
		"month":   req.Month,
	})
}

func (h *PayrollHandler) UpdatePayrollStatus(c *gin.Context) {
	var req payrollStatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.UpdatePayrollStatus(c.Request.Context(), c.Param("id"), req.Status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "payroll not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if h.cache != nil {
		if err := h.cache.InvalidatePayrollCache(c.Request.Context()); err != nil {
			log.Printf("failed to invalidate payroll cache after status update: %v", err)
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "payroll status updated"})
}

func (h *PayrollHandler) GetPayroll(c *gin.Context) {
	if h.cache != nil {
		var cached payrollDetailResponse
		if err := h.cache.Get(c.Request.Context(), services.PayrollCacheKey(c.Param("id")), &cached); err == nil {
			c.JSON(http.StatusOK, gin.H{
				"data": gin.H{
					"payroll": cached.Payroll,
					"items":   cached.Items,
				},
			})
			return
		}
	}

	payroll, items, err := h.service.GetPayrollByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "payroll not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch payroll"})
		return
	}

	h.cachePayrollDetail(c.Request.Context(), payroll, items)
	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"payroll": payroll,
			"items":   items,
		},
	})
}

func (h *PayrollHandler) GetPayrollByMonth(c *gin.Context) {
	month := c.Param("month")
	if h.cache != nil {
		var cached []models.Payroll
		if err := h.cache.Get(c.Request.Context(), services.PayrollByMonthCacheKey(month), &cached); err == nil {
			c.JSON(http.StatusOK, gin.H{"data": cached})
			return
		}
	}

	payrolls, err := h.service.GetPayrollByMonth(c.Request.Context(), month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch payrolls"})
		return
	}

	h.cachePayrollList(c.Request.Context(), services.PayrollByMonthCacheKey(month), payrolls)
	c.JSON(http.StatusOK, gin.H{"data": payrolls})
}

func (h *PayrollHandler) GetPayrollByEmployee(c *gin.Context) {
	employeeID := c.Param("employee_id")
	if h.cache != nil {
		var cached []models.Payroll
		if err := h.cache.Get(c.Request.Context(), services.PayrollByEmployeeCacheKey(employeeID), &cached); err == nil {
			c.JSON(http.StatusOK, gin.H{"data": cached})
			return
		}
	}

	payrolls, err := h.service.GetPayrollByEmployee(c.Request.Context(), employeeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch payrolls"})
		return
	}

	h.cachePayrollList(c.Request.Context(), services.PayrollByEmployeeCacheKey(employeeID), payrolls)
	c.JSON(http.StatusOK, gin.H{"data": payrolls})
}

func (h *PayrollHandler) ExportPayrollCSV(c *gin.Context) {
	month := c.Param("month")
	payrolls, err := h.service.GetPayrollByMonth(c.Request.Context(), month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch payrolls"})
		return
	}

	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	headers := []string{
		"Employee Name",
		"Designation",
		"Department",
		"Employee ID",
		"Month",
		"Gross Salary",
		"Total Deductions",
		"Net Salary",
		"Status",
	}
	if err := writer.Write(headers); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to build csv"})
		return
	}

	for _, payroll := range payrolls {
		employee, err := h.service.GetEmployeeByID(c.Request.Context(), payroll.EmployeeID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to resolve employee for csv export"})
			return
		}

		record := []string{
			employee.Name,
			employee.Designation,
			employee.Department,
			payroll.EmployeeID,
			payroll.Month.Format("2006-01"),
			strconv.FormatFloat(payroll.GrossSalary, 'f', 2, 64),
			strconv.FormatFloat(payroll.TotalDeductions, 'f', 2, 64),
			strconv.FormatFloat(payroll.NetSalary, 'f', 2, 64),
			payroll.Status,
		}
		if err := writer.Write(record); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to build csv"})
			return
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to build csv"})
		return
	}

	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment; filename=payroll_"+month+".csv")
	c.String(http.StatusOK, buffer.String())
}

func (h *PayrollHandler) cachePayrollDetail(ctx context.Context, payroll *models.Payroll, items []models.PayrollItem) {
	if h.cache == nil || payroll == nil {
		return
	}

	payload := payrollDetailResponse{Payroll: payroll, Items: items}
	if err := h.cache.Set(ctx, services.PayrollCacheKey(payroll.ID), payload, 5*time.Minute); err != nil {
		log.Printf("failed to cache payroll %s: %v", payroll.ID, err)
	}
}

func (h *PayrollHandler) cachePayrollList(ctx context.Context, key string, payrolls []models.Payroll) {
	if h.cache == nil {
		return
	}
	if err := h.cache.Set(ctx, key, payrolls, 5*time.Minute); err != nil {
		log.Printf("failed to cache payroll list %s: %v", key, err)
	}
}
