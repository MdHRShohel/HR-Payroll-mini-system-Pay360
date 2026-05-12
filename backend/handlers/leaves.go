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

type LeavesHandler struct {
	repo *repository.LeavesRepository
}

type leavesRequest struct {
	EmployeeID   string `json:"employee_id" binding:"required"`
	Month        string `json:"month" binding:"required"`
	PaidLeaves   int    `json:"paid_leaves"`
	UnpaidLeaves int    `json:"unpaid_leaves"`
	LeaveType    string `json:"leave_type"`
}

func (r *leavesRequest) UnmarshalJSON(data []byte) error {
	type alias leavesRequest
	var raw struct {
		alias
		PaidLeaves   json.RawMessage `json:"paid_leaves"`
		UnpaidLeaves json.RawMessage `json:"unpaid_leaves"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	*r = leavesRequest(raw.alias)

	paidLeaves, err := parseOptionalIntField(raw.PaidLeaves, "paid_leaves")
	if err != nil {
		return err
	}
	unpaidLeaves, err := parseOptionalIntField(raw.UnpaidLeaves, "unpaid_leaves")
	if err != nil {
		return err
	}
	r.PaidLeaves = paidLeaves
	r.UnpaidLeaves = unpaidLeaves
	return nil
}

func parseOptionalIntField(raw json.RawMessage, fieldName string) (int, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, nil
	}

	var intValue int
	if err := json.Unmarshal(raw, &intValue); err == nil {
		return intValue, nil
	}

	var textValue string
	if err := json.Unmarshal(raw, &textValue); err != nil {
		return 0, errors.New(fieldName + " must be an integer")
	}

	textValue = strings.TrimSpace(textValue)
	if textValue == "" {
		return 0, nil
	}

	parsed, err := strconv.Atoi(textValue)
	if err != nil {
		return 0, errors.New(fieldName + " must be a valid integer")
	}

	return parsed, nil
}

func NewLeavesHandler(repo *repository.LeavesRepository) *LeavesHandler {
	return &LeavesHandler{repo: repo}
}

func RegisterLeavesRoutes(group *gin.RouterGroup, handler *LeavesHandler) {
	group.POST("/leaves", handler.Create)
	group.GET("/leaves/:employee_id/:month", handler.GetByEmployeeAndMonth)
	group.PUT("/leaves/:id", handler.Update)
	group.DELETE("/leaves/:id", handler.Delete)
}

func (h *LeavesHandler) Create(c *gin.Context) {
	var req leavesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	leave, err := buildLeaves(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.repo.Create(c.Request.Context(), leave); err != nil {
		switch {
		case isPQError(err, "23503"):
			c.JSON(http.StatusBadRequest, gin.H{"error": "employee not found"})
		case isPQError(err, "23505"):
			c.JSON(http.StatusConflict, gin.H{"error": "leave record already exists for this employee and month"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create leave record"})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": leave})
}

func (h *LeavesHandler) GetByEmployeeAndMonth(c *gin.Context) {
	leave, err := h.repo.GetByEmployeeAndMonth(c.Request.Context(), c.Param("employee_id"), c.Param("month"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "leave record not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch leave record"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": leave})
}

func (h *LeavesHandler) Update(c *gin.Context) {
	var req leavesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	leave, err := buildLeaves(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	leave.ID = c.Param("id")

	if err := h.repo.Update(c.Request.Context(), leave); err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{"error": "leave record not found"})
		case isPQError(err, "23503"):
			c.JSON(http.StatusBadRequest, gin.H{"error": "employee not found"})
		case isPQError(err, "23505"):
			c.JSON(http.StatusConflict, gin.H{"error": "leave record already exists for this employee and month"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update leave record"})
		}
		return
	}

	updated, err := h.repo.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch updated leave record"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": updated})
}

func (h *LeavesHandler) Delete(c *gin.Context) {
	if err := h.repo.Delete(c.Request.Context(), c.Param("id")); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "leave record not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete leave record"})
		return
	}

	c.Status(http.StatusNoContent)
}

func buildLeaves(req leavesRequest) (*models.Leaves, error) {
	month, err := time.Parse(monthLayout, req.Month)
	if err != nil {
		return nil, errors.New("month must be in YYYY-MM format")
	}
	if req.PaidLeaves < 0 {
		return nil, errors.New("paid_leaves must be 0 or greater")
	}
	if req.UnpaidLeaves < 0 {
		return nil, errors.New("unpaid_leaves must be 0 or greater")
	}

	return &models.Leaves{
		EmployeeID:   strings.TrimSpace(req.EmployeeID),
		Month:        month,
		PaidLeaves:   req.PaidLeaves,
		UnpaidLeaves: req.UnpaidLeaves,
		LeaveType:    strings.TrimSpace(req.LeaveType),
	}, nil
}
