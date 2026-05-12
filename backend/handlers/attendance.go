package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"pay360.com/backend/models"
	"pay360.com/backend/repository"
)

const monthLayout = "2006-01"

type AttendanceHandler struct {
	repo *repository.AttendanceRepository
}

type attendanceRequest struct {
	EmployeeID  string `json:"employee_id" binding:"required"`
	Month       string `json:"month" binding:"required"`
	WorkingDays int    `json:"working_days" binding:"required"`
	Status      string `json:"status"`
}

func (r *attendanceRequest) UnmarshalJSON(data []byte) error {
	type alias attendanceRequest
	var raw struct {
		alias
		WorkingDays json.RawMessage `json:"working_days"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	*r = attendanceRequest(raw.alias)

	if len(raw.WorkingDays) == 0 || string(raw.WorkingDays) == "null" {
		return errors.New("working_days is required")
	}

	if err := json.Unmarshal(raw.WorkingDays, &r.WorkingDays); err == nil {
		return nil
	}

	var workingDaysText string
	if err := json.Unmarshal(raw.WorkingDays, &workingDaysText); err != nil {
		return errors.New("working_days must be an integer")
	}

	workingDaysText = strings.TrimSpace(workingDaysText)
	if workingDaysText == "" {
		return errors.New("working_days is required")
	}

	parsed, err := strconv.Atoi(workingDaysText)
	if err != nil {
		return errors.New("working_days must be a valid integer")
	}

	r.WorkingDays = parsed
	return nil
}

func NewAttendanceHandler(repo *repository.AttendanceRepository) *AttendanceHandler {
	return &AttendanceHandler{repo: repo}
}

func RegisterAttendanceRoutes(group *gin.RouterGroup, handler *AttendanceHandler) {
	group.POST("/attendance", handler.Create)
	group.GET("/attendance/:employee_id/:month", handler.GetByEmployeeAndMonth)
	group.PUT("/attendance/:id", handler.Update)
	group.DELETE("/attendance/:id", handler.Delete)
}

func (h *AttendanceHandler) Create(c *gin.Context) {
	var req attendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attendance, err := buildAttendance(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.repo.Create(c.Request.Context(), attendance); err != nil {
		switch {
		case isPQError(err, "23503"):
			c.JSON(http.StatusBadRequest, gin.H{"error": "employee not found"})
		case isPQError(err, "23505"):
			c.JSON(http.StatusConflict, gin.H{"error": "attendance already exists for this employee and month"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create attendance"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": attendance})
}

func (h *AttendanceHandler) GetByEmployeeAndMonth(c *gin.Context) {
	attendance, err := h.repo.GetByEmployeeAndMonth(c.Request.Context(), c.Param("employee_id"), c.Param("month"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "attendance not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch attendance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": attendance})
}

func (h *AttendanceHandler) Update(c *gin.Context) {
	var req attendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	attendance, err := buildAttendance(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	attendance.ID = c.Param("id")

	if err := h.repo.Update(c.Request.Context(), attendance); err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{"error": "attendance not found"})
		case isPQError(err, "23503"):
			c.JSON(http.StatusBadRequest, gin.H{"error": "employee not found"})
		case isPQError(err, "23505"):
			c.JSON(http.StatusConflict, gin.H{"error": "attendance already exists for this employee and month"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update attendance"})
		}
		return
	}

	updated, err := h.repo.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch updated attendance"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": updated})
}

func (h *AttendanceHandler) Delete(c *gin.Context) {
	if err := h.repo.Delete(c.Request.Context(), c.Param("id")); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "attendance not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete attendance"})
		return
	}

	c.Status(http.StatusNoContent)
}

func buildAttendance(req attendanceRequest) (*models.Attendance, error) {
	month, err := time.Parse(monthLayout, req.Month)
	if err != nil {
		return nil, errors.New("month must be in YYYY-MM format")
	}

	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "present"
	}
	if req.WorkingDays < 0 || req.WorkingDays > 31 {
		return nil, errors.New("working_days must be between 0 and 31")
	}

	return &models.Attendance{
		EmployeeID:  strings.TrimSpace(req.EmployeeID),
		Month:       month,
		WorkingDays: req.WorkingDays,
		Status:      status,
	}, nil
}
