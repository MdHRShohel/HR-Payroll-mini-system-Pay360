package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"pay360.com/backend/models"
	"pay360.com/backend/repository"
	"pay360.com/backend/services"
)

const employeeDateLayout = "2006-01-02"
const employeeListCacheTTL = 5 * time.Minute
const employeeDetailCacheTTL = 10 * time.Minute

type EmployeeHandler struct {
	repo  *repository.EmployeeRepository
	cache *services.CacheService
}

type employeeRequest struct {
	Name        string  `json:"name" binding:"required"`
	Designation string  `json:"designation" binding:"required"`
	Department  string  `json:"department" binding:"required"`
	JoiningDate string  `json:"joining_date" binding:"required"`
	BaseSalary  float64 `json:"base_salary" binding:"required"`
	Status      string  `json:"status"`
}

func (r *employeeRequest) UnmarshalJSON(data []byte) error {
	type alias employeeRequest
	var raw struct {
		alias
		BaseSalary json.RawMessage `json:"base_salary"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	*r = employeeRequest(raw.alias)

	if len(raw.BaseSalary) == 0 || string(raw.BaseSalary) == "null" {
		return errors.New("base_salary is required")
	}

	if err := json.Unmarshal(raw.BaseSalary, &r.BaseSalary); err == nil {
		return nil
	}

	var salaryText string
	if err := json.Unmarshal(raw.BaseSalary, &salaryText); err != nil {
		return errors.New("base_salary must be a number")
	}

	salaryText = strings.TrimSpace(salaryText)
	if salaryText == "" {
		return errors.New("base_salary is required")
	}

	parsed, err := strconv.ParseFloat(salaryText, 64)
	if err != nil {
		return errors.New("base_salary must be a valid number")
	}

	r.BaseSalary = parsed
	return nil
}

func NewEmployeeHandler(repo *repository.EmployeeRepository, cache *services.CacheService) *EmployeeHandler {
	return &EmployeeHandler{repo: repo, cache: cache}
}

func RegisterEmployeeRoutes(group *gin.RouterGroup, handler *EmployeeHandler) {
	group.GET("/employees", handler.List)
	group.POST("/employees", handler.Create)
	group.GET("/employees/:id", handler.GetByID)
	group.PUT("/employees/:id", handler.Update)
	group.DELETE("/employees/:id", handler.Delete)
}

func (h *EmployeeHandler) List(c *gin.Context) {
	if h.cache != nil {
		var cached []models.Employee
		if err := h.cache.Get(c.Request.Context(), services.EmployeeListCacheKey(), &cached); err == nil {
			c.JSON(http.StatusOK, gin.H{"data": cached})
			return
		}
	}

	employees, err := h.repo.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list employees"})
		return
	}

	h.cacheEmployees(c.Request.Context(), employees)
	c.JSON(http.StatusOK, gin.H{"data": employees})
}

func (h *EmployeeHandler) Create(c *gin.Context) {
	var req employeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	employee, err := buildEmployee(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.repo.Create(c.Request.Context(), employee); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create employee"})
		return
	}

	h.invalidateEmployeeCache(c.Request.Context(), employee.ID)
	h.cacheEmployee(c.Request.Context(), employee)

	c.JSON(http.StatusCreated, gin.H{"data": employee})
}

func (h *EmployeeHandler) GetByID(c *gin.Context) {
	if h.cache != nil {
		var cached models.Employee
		if err := h.cache.Get(c.Request.Context(), services.EmployeeCacheKey(c.Param("id")), &cached); err == nil {
			c.JSON(http.StatusOK, gin.H{"data": cached})
			return
		}
	}

	employee, err := h.repo.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch employee"})
		return
	}

	h.cacheEmployee(c.Request.Context(), employee)
	c.JSON(http.StatusOK, gin.H{"data": employee})
}

func (h *EmployeeHandler) Update(c *gin.Context) {
	var req employeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	employee, err := buildEmployee(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	employee.ID = c.Param("id")

	if err := h.repo.Update(c.Request.Context(), employee); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update employee"})
		return
	}

	updated, err := h.repo.GetByID(c.Request.Context(), employee.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch updated employee"})
		return
	}

	h.invalidateEmployeeCache(c.Request.Context(), employee.ID)
	h.cacheEmployee(c.Request.Context(), updated)

	c.JSON(http.StatusOK, gin.H{"data": updated})
}

func (h *EmployeeHandler) Delete(c *gin.Context) {
	if err := h.repo.Delete(c.Request.Context(), c.Param("id")); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "employee not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete employee"})
		return
	}

	h.invalidateEmployeeCache(c.Request.Context(), c.Param("id"))
	c.Status(http.StatusNoContent)
}

func buildEmployee(req employeeRequest) (*models.Employee, error) {
	joiningDate, err := time.Parse(employeeDateLayout, req.JoiningDate)
	if err != nil {
		return nil, errors.New("joining_date must be in YYYY-MM-DD format")
	}

	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "active"
	}
	if req.BaseSalary <= 0 {
		return nil, errors.New("base_salary must be greater than 0")
	}

	return &models.Employee{
		Name:        strings.TrimSpace(req.Name),
		Designation: strings.TrimSpace(req.Designation),
		Department:  strings.TrimSpace(req.Department),
		JoiningDate: joiningDate,
		BaseSalary:  req.BaseSalary,
		Status:      status,
	}, nil
}

func (h *EmployeeHandler) cacheEmployees(ctx context.Context, employees []models.Employee) {
	if h.cache == nil {
		return
	}
	if err := h.cache.Set(ctx, services.EmployeeListCacheKey(), employees, employeeListCacheTTL); err != nil {
		log.Printf("failed to cache employee list: %v", err)
	}
}

func (h *EmployeeHandler) cacheEmployee(ctx context.Context, employee *models.Employee) {
	if h.cache == nil || employee == nil {
		return
	}
	if err := h.cache.Set(ctx, services.EmployeeCacheKey(employee.ID), employee, employeeDetailCacheTTL); err != nil {
		log.Printf("failed to cache employee %s: %v", employee.ID, err)
	}
}

func (h *EmployeeHandler) invalidateEmployeeCache(ctx context.Context, employeeID string) {
	if h.cache == nil {
		return
	}
	if err := h.cache.Delete(ctx, services.EmployeeListCacheKey(), services.EmployeeCacheKey(employeeID)); err != nil {
		log.Printf("failed to invalidate employee cache for %s: %v", employeeID, err)
	}
}
