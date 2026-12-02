package utils

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
)

// RetryConfig represents retry configuration
type RetryConfig struct {
	MaxAttempts int              // Maximum retry attempts (default: 3)
	Delay       time.Duration    // Initial delay between retries (default: 1s)
	Backoff     bool             // Enable exponential backoff (default: true)
	ShouldRetry func(error) bool // Custom function to determine if error should be retried
}

// DefaultRetryConfig returns a default retry configuration
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxAttempts: 3,
		Delay:       time.Second,
		Backoff:     true,
		ShouldRetry: DefaultShouldRetry,
	}
}

// RetryableOperation executes the given operation with retry logic
func RetryableOperation(operation func() error, operationName string, config *RetryConfig) error {
	return RetryableOperationContext(context.Background(), operation, operationName, config)
}
func RetryableOperationContext(ctx context.Context, operation func() error, operationName string, config *RetryConfig) error {
	if config == nil {
		config = DefaultRetryConfig()
	}

	copyConfig := *config
	config = &copyConfig
	// Set defaults if not provided
	if config.MaxAttempts == 0 {
		config.MaxAttempts = 3
	}
	if config.Delay == 0 {
		config.Delay = time.Second
	}
	if config.ShouldRetry == nil {
		config.ShouldRetry = DefaultShouldRetry
	}

	var lastErr error
	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		lastErr = operation()
		if lastErr == nil {
			return nil // Success
		}

		// Check if the error should be retried
		if !config.ShouldRetry(lastErr) {
			log.Printf("[Retry] %s failed with non-retryable error on attempt %d: %v", operationName, attempt, lastErr)
			return lastErr
		}

		if attempt < config.MaxAttempts {
			delay := calculateDelay(config, attempt)
			log.Printf("[Retry] %s failed on attempt %d/%d, retrying in %v: %v", operationName, attempt, config.MaxAttempts, delay, lastErr)
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		} else {
			log.Printf("[Retry] %s failed on final attempt %d/%d: %v", operationName, attempt, config.MaxAttempts, lastErr)
		}
	}
	return fmt.Errorf("operation %s failed after %d attempts: %w", operationName, config.MaxAttempts, lastErr)
}

// DefaultShouldRetry determines if an error should be retried based on common patterns
func DefaultShouldRetry(err error) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())

	// Don't retry authentication/authorization errors
	if strings.Contains(errStr, "unauthorized") ||
		strings.Contains(errStr, "forbidden") ||
		strings.Contains(errStr, "invalid credentials") ||
		strings.Contains(errStr, "access denied") {
		return false
	}

	// Don't retry 4xx client errors (except 408, 429)
	if strings.Contains(errStr, "400") ||
		strings.Contains(errStr, "401") ||
		strings.Contains(errStr, "403") ||
		strings.Contains(errStr, "404") ||
		strings.Contains(errStr, "not found") ||
		strings.Contains(errStr, "functionnotfound") ||
		strings.Contains(errStr, "triggernotfound") ||
		strings.Contains(errStr, "aliasnotfound") ||
		strings.Contains(errStr, "invalid parameter") ||
		strings.Contains(errStr, "bad request") ||
		strings.Contains(errStr, "malformed") {
		return false
	}

	// Retry network errors, timeouts, and server errors
	if strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "connection") ||
		strings.Contains(errStr, "network") ||
		strings.Contains(errStr, "server error") ||
		strings.Contains(errStr, "internal error") ||
		strings.Contains(errStr, "service unavailable") ||
		strings.Contains(errStr, "too many requests") ||
		strings.Contains(errStr, "throttling") ||
		strings.Contains(errStr, "rate limit") {
		return true
	}

	// Retry 5xx HTTP status codes
	if strings.Contains(errStr, "500") ||
		strings.Contains(errStr, "502") ||
		strings.Contains(errStr, "503") ||
		strings.Contains(errStr, "504") {
		return true
	}

	// Default: don't retry unknown errors to be safe
	return false
}

// NetworkErrorShouldRetry is a more aggressive retry policy for network operations
func NetworkErrorShouldRetry(err error) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())

	// Don't retry authentication/authorization errors
	if strings.Contains(errStr, "unauthorized") ||
		strings.Contains(errStr, "forbidden") ||
		strings.Contains(errStr, "invalid credentials") ||
		strings.Contains(errStr, "access denied") {
		return false
	}

	// Don't retry 4xx client errors (except 408, 429)
	if strings.Contains(errStr, "400") ||
		strings.Contains(errStr, "401") ||
		strings.Contains(errStr, "403") ||
		strings.Contains(errStr, "404") ||
		strings.Contains(errStr, "bad request") ||
		strings.Contains(errStr, "not found") {
		return false
	}

	// Retry network, timeout, and server errors more aggressively
	if strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "connection") ||
		strings.Contains(errStr, "network") ||
		strings.Contains(errStr, "dial") ||
		strings.Contains(errStr, "eof") ||
		strings.Contains(errStr, "reset") ||
		strings.Contains(errStr, "server") ||
		strings.Contains(errStr, "internal") ||
		strings.Contains(errStr, "unavailable") ||
		strings.Contains(errStr, "too many") ||
		strings.Contains(errStr, "throttl") ||
		strings.Contains(errStr, "rate limit") ||
		strings.Contains(errStr, "408") ||
		strings.Contains(errStr, "429") ||
		strings.Contains(errStr, "5") { // Any 5xx error
		return true
	}

	// Default: retry unknown errors for network operations
	return true
}

// calculateDelay calculates the delay for the given attempt
func calculateDelay(config *RetryConfig, attempt int) time.Duration {
	delay := config.Delay
	if config.Backoff && attempt > 1 {
		// Exponential backoff: multiply by 2^(attempt-1)
		multiplier := 1 << (attempt - 1)
		delay = time.Duration(multiplier) * config.Delay

		// Cap the maximum delay to avoid extremely long waits
		maxDelay := 30 * time.Second
		if delay > maxDelay {
			delay = maxDelay
		}
	}
	return delay
}
