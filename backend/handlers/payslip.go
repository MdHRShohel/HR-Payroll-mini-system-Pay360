package handlers

import (
	"fmt"
	"net/http"
	"pay360.com/backend/services"
	"pay360.com/backend/utils"

	"github.com/gin-gonic/gin"
)

type PayslipHandler struct {
	service *services.PayslipService
}

func NewPayslipHandler(service *services.PayslipService) *PayslipHandler {
	return &PayslipHandler{service: service}
}

func RegisterPayslipRoutes(group *gin.RouterGroup, handler *PayslipHandler) {
	group.GET("/payslips", handler.ListPayslips)
	group.POST("/payslips/:payroll_id/generate", handler.GeneratePayslip)
	group.GET("/payslips/:id", handler.GetPayslip)
	group.GET("/payslips/:id/download", handler.DownloadPayslip)
}

// GeneratePayslip generates a PDF payslip for a payroll record
// POST /api/v1/payslips/:payroll_id/generate
func (h *PayslipHandler) GeneratePayslip(c *gin.Context) {
	payrollID := c.Param("payroll_id")

	payslip, err := h.service.GeneratePayslip(c.Request.Context(), payrollID)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.ErrorResponse("Failed to generate payslip", err.Error()))
		return
	}

	c.JSON(http.StatusCreated, utils.SuccessResponse("Payslip generated", payslip))
}

// GetPayslip retrieves a payslip with details
// GET /api/v1/payslips/:id
func (h *PayslipHandler) GetPayslip(c *gin.Context) {
	payslipID := c.Param("id")

	detail, err := h.service.GetPayslip(c.Request.Context(), payslipID)
	if err != nil {
		c.JSON(http.StatusNotFound, utils.ErrorResponse("Payslip not found", err.Error()))
		return
	}

	c.JSON(http.StatusOK, utils.SuccessResponse("Payslip retrieved", detail))
}

// DownloadPayslip downloads the PDF payslip
// GET /api/v1/payslips/:id/download
func (h *PayslipHandler) DownloadPayslip(c *gin.Context) {
	payslipID := c.Param("id")

	detail, err := h.service.GetPayslip(c.Request.Context(), payslipID)
	if err != nil {
		c.JSON(http.StatusNotFound, utils.ErrorResponse("Payslip not found", err.Error()))
		return
	}

	// Set response headers for PDF download
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", detail.Payslip.FileName))
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Length", fmt.Sprintf("%d", detail.Payslip.FileSize))

	// Write PDF to response body
	c.Writer.Write(detail.Payslip.PdfData)
	c.Status(http.StatusOK)
}

// ListPayslips retrieves all payslips
// GET /api/v1/payslips
func (h *PayslipHandler) ListPayslips(c *gin.Context) {
	limit, offset := utils.GetPaginationParams(c)

	payslips, err := h.service.ListPayslips(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.ErrorResponse("Failed to fetch payslips", err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": payslips,
	})
}
