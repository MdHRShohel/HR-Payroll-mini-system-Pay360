package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

type CacheService struct {
	client *redis.Client
}

func NewCacheService(redisClient *redis.Client) *CacheService {
	return &CacheService{
		client: redisClient,
	}
}

// Set sets a value in cache with expiration
func (c *CacheService) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	return c.client.Set(ctx, key, data, expiration).Err()
}

// Get retrieves a value from cache and unmarshals it
func (c *CacheService) Get(ctx context.Context, key string, dest interface{}) error {
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("key not found")
		}
		return err
	}

	return json.Unmarshal([]byte(val), dest)
}

// Delete removes a key from cache
func (c *CacheService) Delete(ctx context.Context, keys ...string) error {
	return c.client.Del(ctx, keys...).Err()
}

// InvalidateByPattern deletes all keys matching a pattern
func (c *CacheService) InvalidateByPattern(ctx context.Context, pattern string) error {
	iter := c.client.Scan(ctx, 0, pattern, 0).Iterator()

	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		return err
	}

	if len(keys) > 0 {
		return c.client.Del(ctx, keys...).Err()
	}

	return nil
}

// Exists checks if a key exists
func (c *CacheService) Exists(ctx context.Context, key string) (bool, error) {
	exists, err := c.client.Exists(ctx, key).Result()
	return exists > 0, err
}

// PayrollCacheKey generates a cache key for payroll data
func PayrollCacheKey(payrollID string) string {
	return fmt.Sprintf("payroll:%s", payrollID)
}

// PayrollByMonthCacheKey generates a cache key for payroll by month
func PayrollByMonthCacheKey(month string) string {
	return fmt.Sprintf("payroll:month:%s", month)
}

// PayrollByEmployeeCacheKey generates a cache key for payroll by employee
func PayrollByEmployeeCacheKey(employeeID string) string {
	return fmt.Sprintf("payroll:employee:%s", employeeID)
}

// EmployeeCacheKey generates a cache key for employee data
func EmployeeCacheKey(employeeID string) string {
	return fmt.Sprintf("employee:%s", employeeID)
}

// EmployeeListCacheKey generates a cache key for employee list
func EmployeeListCacheKey() string {
	return "employees:list"
}

// PayslipCacheKey generates a cache key for payslip data
func PayslipCacheKey(payslipID string) string {
	return fmt.Sprintf("payslip:%s", payslipID)
}

// InvalidatePayrollCache invalidates all payroll-related cache
func (c *CacheService) InvalidatePayrollCache(ctx context.Context) error {
	return c.InvalidateByPattern(ctx, "payroll:*")
}

// InvalidateEmployeeCache invalidates all employee-related cache
func (c *CacheService) InvalidateEmployeeCache(ctx context.Context) error {
	return c.InvalidateByPattern(ctx, "employee:*")
}
