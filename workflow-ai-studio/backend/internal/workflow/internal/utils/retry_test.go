package utils

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestDefaultRetryConfig tests the default retry configuration
func TestDefaultRetryConfig(t *testing.T) {
	config := DefaultRetryConfig()

	assert.Equal(t, 3, config.MaxAttempts)
	assert.Equal(t, time.Second, config.Delay)
	assert.True(t, config.Backoff)
	assert.NotNil(t, config.ShouldRetry)
}

// TestDefaultShouldRetry tests the default error classification logic
func TestDefaultShouldRetry(t *testing.T) {
	// @SubTest: Non-retryable authentication errors
	// @Description: Authentication and authorization errors should not be retried
	// @Input: Authentication/authorization error messages
	// @Expected: DefaultShouldRetry returns false
	t.Run("non_retryable_auth_errors", func(t *testing.T) {
		authErrors := []error{
			errors.New("unauthorized access"),
			errors.New("forbidden operation"),
			errors.New("invalid credentials provided"),
			errors.New("access denied to resource"),
		}

		for _, err := range authErrors {
			assert.False(t, DefaultShouldRetry(err), "Auth error should not be retryable: %v", err)
		}
	})

	// @SubTest: Non-retryable validation errors
	// @Description: Validation and client errors should not be retried
	// @Input: Validation error messages
	// @Expected: DefaultShouldRetry returns false
	t.Run("non_retryable_validation_errors", func(t *testing.T) {
		validationErrors := []error{
			errors.New("invalid parameter value"),
			errors.New("bad request format"),
			errors.New("malformed json payload"),
		}

		for _, err := range validationErrors {
			assert.False(t, DefaultShouldRetry(err), "Validation error should not be retryable: %v", err)
		}
	})

	// @SubTest: Retryable network and server errors
	// @Description: Network timeouts and server errors should be retried
	// @Input: Network and server error messages
	// @Expected: DefaultShouldRetry returns true
	t.Run("retryable_network_server_errors", func(t *testing.T) {
		retryableErrors := []error{
			errors.New("connection timeout occurred"),
			errors.New("network connection failed"),
			errors.New("server error - please try again"),
			errors.New("internal error in service"),
			errors.New("service unavailable temporarily"),
			errors.New("too many requests - rate limited"),
			errors.New("throttling limit exceeded"),
			errors.New("rate limit exceeded"),
		}

		for _, err := range retryableErrors {
			assert.True(t, DefaultShouldRetry(err), "Network/server error should be retryable: %v", err)
		}
	})

	// @SubTest: Nil error handling
	// @Description: Nil errors should not be retried
	// @Input: Nil error
	// @Expected: DefaultShouldRetry returns false
	t.Run("nil_error", func(t *testing.T) {
		assert.False(t, DefaultShouldRetry(nil), "Nil error should not be retryable")
	})
}

func TestDefaultShouldRetry_404Errors(t *testing.T) {
	tests := []struct {
		name        string
		errorMsg    string
		shouldRetry bool
	}{
		{
			name:        "404 Not Found",
			errorMsg:    "StatusCode: 404, Code: FunctionNotFound, Message: function does not exist",
			shouldRetry: false,
		},
		{
			name:        "Trigger Not Found",
			errorMsg:    "StatusCode: 404, Code: TriggerNotFound, Message: trigger does not exist",
			shouldRetry: false,
		},
		{
			name:        "Alias Not Found",
			errorMsg:    "StatusCode: 404, Code: AliasNotFound, Message: alias does not exist",
			shouldRetry: false,
		},
		{
			name:        "Generic 404",
			errorMsg:    "404 Not Found",
			shouldRetry: false,
		},
		{
			name:        "Network timeout should retry",
			errorMsg:    "timeout: context deadline exceeded",
			shouldRetry: true,
		},
		{
			name:        "Server error should retry",
			errorMsg:    "500 Internal Server Error",
			shouldRetry: true,
		},
		{
			name:        "Rate limit should retry",
			errorMsg:    "too many requests",
			shouldRetry: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := errors.New(tt.errorMsg)
			result := DefaultShouldRetry(err)

			if result != tt.shouldRetry {
				t.Errorf("DefaultShouldRetry() = %v, want %v for error: %s", result, tt.shouldRetry, tt.errorMsg)
			}
		})
	}
}

// TestNetworkErrorShouldRetry tests the network error retry policy
func TestNetworkErrorShouldRetry(t *testing.T) {
	// @SubTest: Aggressive network error retry
	// @Description: Network errors should be retried more aggressively
	// @Input: Various network error patterns
	// @Expected: NetworkErrorShouldRetry returns true for most network errors
	t.Run("aggressive_network_retry", func(t *testing.T) {
		networkErrors := []error{
			errors.New("dial tcp: connection refused"),
			errors.New("EOF"),
			errors.New("connection reset by peer"),
			errors.New("some unknown network error"),
		}

		for _, err := range networkErrors {
			assert.True(t, NetworkErrorShouldRetry(err), "Network error should be retryable: %v", err)
		}
	})

	// @SubTest: Still avoid auth errors
	// @Description: Auth errors should still not be retried even with aggressive policy
	// @Input: Authentication error messages
	// @Expected: NetworkErrorShouldRetry returns false
	t.Run("still_avoid_auth_errors", func(t *testing.T) {
		authErrors := []error{
			errors.New("unauthorized"),
			errors.New("forbidden"),
			errors.New("401 Unauthorized"),
		}

		for _, err := range authErrors {
			assert.False(t, NetworkErrorShouldRetry(err), "Auth error should not be retryable: %v", err)
		}
	})
}

func TestNetworkErrorShouldRetry_404Errors(t *testing.T) {
	tests := []struct {
		name        string
		errorMsg    string
		shouldRetry bool
	}{
		{
			name:        "404 Not Found",
			errorMsg:    "StatusCode: 404, Code: FunctionNotFound, Message: function does not exist",
			shouldRetry: false,
		},
		{
			name:        "Network timeout should retry",
			errorMsg:    "timeout: context deadline exceeded",
			shouldRetry: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := errors.New(tt.errorMsg)
			result := NetworkErrorShouldRetry(err)

			if result != tt.shouldRetry {
				t.Errorf("NetworkErrorShouldRetry() = %v, want %v for error: %s", result, tt.shouldRetry, tt.errorMsg)
			}
		})
	}
}

// TestRetryableOperation tests the main retry operation logic
func TestRetryableOperation(t *testing.T) {
	// @SubTest: Successful operation on first attempt
	// @Description: Tests that successful operations are not retried
	// @Input: Operation that succeeds immediately
	// @Expected: Operation should succeed without retries
	t.Run("success_on_first_attempt", func(t *testing.T) {
		config := &RetryConfig{
			MaxAttempts: 3,
			Delay:       10 * time.Millisecond,
			Backoff:     false,
			ShouldRetry: DefaultShouldRetry,
		}

		attempts := 0
		operation := func() error {
			attempts++
			return nil // Success on first try
		}

		err := RetryableOperation(operation, "TestOperation", config)
		assert.NoError(t, err)
		assert.Equal(t, 1, attempts, "Operation should only be attempted once")
	})

	// @SubTest: Success after retries
	// @Description: Tests that operations succeed after some failures
	// @Input: Operation that fails twice then succeeds
	// @Expected: Operation should succeed on third attempt
	t.Run("success_after_retries", func(t *testing.T) {
		config := &RetryConfig{
			MaxAttempts: 3,
			Delay:       10 * time.Millisecond,
			Backoff:     false,
			ShouldRetry: DefaultShouldRetry,
		}

		attempts := 0
		operation := func() error {
			attempts++
			if attempts < 3 {
				return errors.New("network connection failed") // Retryable error
			}
			return nil // Success on third try
		}

		start := time.Now()
		err := RetryableOperation(operation, "TestOperation", config)
		duration := time.Since(start)

		assert.NoError(t, err)
		assert.Equal(t, 3, attempts, "Operation should be attempted 3 times")
		// Should have waited ~20ms (2 retries * 10ms delay)
		assert.GreaterOrEqual(t, duration, 20*time.Millisecond, "Should have waited for retries")
	})

	// @SubTest: Non-retryable error stops retry
	// @Description: Tests that non-retryable errors stop retry attempts immediately
	// @Input: Operation that fails with non-retryable error
	// @Expected: Operation should fail immediately without retries
	t.Run("non_retryable_error_stops_retry", func(t *testing.T) {
		config := &RetryConfig{
			MaxAttempts: 3,
			Delay:       10 * time.Millisecond,
			Backoff:     false,
			ShouldRetry: DefaultShouldRetry,
		}

		attempts := 0
		operation := func() error {
			attempts++
			return errors.New("unauthorized access") // Non-retryable error
		}

		err := RetryableOperation(operation, "TestOperation", config)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unauthorized access")
		assert.Equal(t, 1, attempts, "Operation should only be attempted once for non-retryable error")
	})

	// @SubTest: Custom retry logic
	// @Description: Tests that custom retry logic is respected
	// @Input: Custom shouldRetry function and operation
	// @Expected: Custom retry logic should be used
	t.Run("custom_retry_logic", func(t *testing.T) {
		config := &RetryConfig{
			MaxAttempts: 3,
			Delay:       10 * time.Millisecond,
			Backoff:     false,
			ShouldRetry: func(err error) bool {
				// Custom logic: retry anything with "custom" in the message
				return err != nil && err.Error() == "custom error"
			},
		}

		attempts := 0
		operation := func() error {
			attempts++
			return errors.New("custom error")
		}

		err := RetryableOperation(operation, "TestOperation", config)
		assert.Error(t, err)
		assert.Equal(t, 3, attempts, "Should use custom retry logic")
	})

	// @SubTest: Nil config uses defaults
	// @Description: Tests that nil configuration uses default values
	// @Input: Nil configuration
	// @Expected: Default configuration should be used
	t.Run("nil_config_uses_defaults", func(t *testing.T) {
		attempts := 0
		operation := func() error {
			attempts++
			return errors.New("timeout") // Retryable with default logic
		}

		err := RetryableOperation(operation, "TestOperation", nil)
		assert.Error(t, err)
		assert.Equal(t, 3, attempts, "Should use default max attempts")
	})
}

// TestCalculateDelay tests the delay calculation function
func TestCalculateDelay(t *testing.T) {
	// @SubTest: Linear delay without backoff
	// @Description: Tests delay calculation when exponential backoff is disabled
	// @Input: Backoff = false, various attempt numbers
	// @Expected: Delay should remain constant regardless of attempt number
	t.Run("linear_delay_no_backoff", func(t *testing.T) {
		config := &RetryConfig{
			Delay:   2 * time.Second,
			Backoff: false,
		}

		// All attempts should have the same delay
		for attempt := 1; attempt <= 5; attempt++ {
			delay := calculateDelay(config, attempt)
			assert.Equal(t, 2*time.Second, delay, "Delay should be constant for attempt %d", attempt)
		}
	})

	// @SubTest: Exponential backoff delay
	// @Description: Tests delay calculation with exponential backoff enabled
	// @Input: Backoff = true, various attempt numbers
	// @Expected: Delay should increase exponentially with each attempt
	t.Run("exponential_backoff_delay", func(t *testing.T) {
		config := &RetryConfig{
			Delay:   time.Second,
			Backoff: true,
		}

		expectedDelays := []time.Duration{
			time.Second,      // attempt 1: 1s
			2 * time.Second,  // attempt 2: 2s
			4 * time.Second,  // attempt 3: 4s
			8 * time.Second,  // attempt 4: 8s
			16 * time.Second, // attempt 5: 16s
		}

		for attempt := 1; attempt <= 5; attempt++ {
			delay := calculateDelay(config, attempt)
			expected := expectedDelays[attempt-1]
			assert.Equal(t, expected, delay, "Exponential backoff delay incorrect for attempt %d", attempt)
		}
	})

	// @SubTest: Maximum delay cap
	// @Description: Tests that delay is capped at maximum value (30 seconds)
	// @Input: High attempt number that would exceed maximum delay
	// @Expected: Delay should be capped at 30 seconds
	t.Run("maximum_delay_cap", func(t *testing.T) {
		config := &RetryConfig{
			Delay:   time.Second,
			Backoff: true,
		}

		// Attempt that would result in delay > 30s (2^10 = 1024s)
		delay := calculateDelay(config, 10)
		maxDelay := 30 * time.Second
		assert.Equal(t, maxDelay, delay, "Delay should be capped at maximum value")
	})
}
