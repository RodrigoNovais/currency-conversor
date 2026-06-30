package main

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		expected      *ParsedArgs
		expectedError error
	}{
		{
			name:          "No arguments",
			args:          []string{},
			expected:      nil,
			expectedError: ErrValueMissing,
		},
		{
			name:          "Missing target",
			args:          []string{"100"},
			expected:      nil,
			expectedError: ErrMissingTarget,
		},
		{
			name:          "Valid arguments",
			args:          []string{"100", "usd"},
			expected:      &ParsedArgs{Amount: "100", Target: "USD"},
			expectedError: nil,
		},
		{
			name:          "Too many arguments",
			args:          []string{"100", "USD", "extra"},
			expected:      nil,
			expectedError: ErrInvalidArguments,
		},
		{
			name:          "Currency case normalization",
			args:          []string{"50", "eur"},
			expected:      &ParsedArgs{Amount: "50", Target: "EUR"},
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseArgs(tt.args)

			if !errors.Is(err, tt.expectedError) {
				t.Errorf("Expected error %v, got %v", tt.expectedError, err)
				return
			}
			if tt.expected == nil {
				return
			}
			if result.Amount != tt.expected.Amount {
				t.Errorf("Expected amount %q, got %q", tt.expected.Amount, result.Amount)
			}
			if result.Target != tt.expected.Target {
				t.Errorf("Expected target %q, got %q", tt.expected.Target, result.Target)
			}
		})
	}
}

func TestConvert(t *testing.T) {
	tests := []struct {
		name           string
		amount         float64
		currency       string
		expectedResult float64
		expectedError  error
	}{
		{
			name:           "Valid USD conversion",
			amount:         100,
			currency:       "USD",
			expectedResult: 15.1,
			expectedError:  nil,
		},
		{
			name:           "Valid EUR conversion",
			amount:         100,
			currency:       "EUR",
			expectedResult: 13.7,
			expectedError:  nil,
		},
		{
			name:           "Valid JPY conversion",
			amount:         1,
			currency:       "JPY",
			expectedResult: 16.29,
			expectedError:  nil,
		},
		{
			name:           "Invalid currency",
			amount:         100,
			currency:       "XYZ",
			expectedResult: 0,
			expectedError:  ErrCurrencyNotFound,
		},
		{
			name:           "Zero amount",
			amount:         0,
			currency:       "USD",
			expectedResult: 0,
			expectedError:  nil,
		},
		{
			name:           "Very small amount",
			amount:         0.01,
			currency:       "USD",
			expectedResult: 0.00151,
			expectedError:  nil,
		},
		{
			name:           "Very large amount",
			amount:         999999999,
			currency:       "USD",
			expectedResult: 150999999.849,
			expectedError:  nil,
		},
		{
			name:           "Case insensitive currency",
			amount:         100,
			currency:       "usd",
			expectedResult: 15.1,
			expectedError:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := convert(tt.amount, tt.currency)

			if tt.expectedError != nil && err == nil {
				t.Errorf("Expected error %v, got nil", tt.expectedError)
				return
			}
			if tt.expectedError != nil && !errors.Is(err, tt.expectedError) {
				t.Errorf("Expected error type %v, got %v", tt.expectedError, err)
				return
			}
			if tt.expectedError == nil && err != nil {
				t.Errorf("Expected no error, got %v", err)
				return
			}
			if tt.expectedError == nil && math.Abs(result - tt.expectedResult) > 0.0001 {
				t.Errorf("Expected result %.2f, got %.2f", tt.expectedResult, result)
				return
			}
		})
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		expectError   bool
		expectedError error
	}{
		{
			name:          "Valid arguments",
			args:          []string{"100", "USD"},
			expectError:   false,
			expectedError: nil,
		},
		{
			name:          "Invalid amount format",
			args:          []string{"abc", "USD"},
			expectError:   true,
			expectedError: ErrInvalidValue,
		},
		{
			name:          "Missing target currency",
			args:          []string{"100"},
			expectError:   false,
			expectedError: nil,
		},
		{
			name:          "Too many arguments",
			args:          []string{"100", "USD", "extra"},
			expectError:   false,
			expectedError: nil,
		},
		{
			name:          "No arguments",
			args:          []string{},
			expectError:   false,
			expectedError: nil,
		},
		{
			name:          "Invalid currency",
			args:          []string{"100", "XYZ"},
			expectError:   true,
			expectedError: ErrCurrencyNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := new(strings.Builder)
			err := run(buf, tt.args)

			if tt.expectError && err == nil {
				t.Errorf("Expected error, got nil")
				return
			}
			if !tt.expectError && err != nil {
				t.Errorf("Expected no error, got %v", err)
				return
			}
			if tt.expectError && tt.expectedError != nil && !errors.Is(err, tt.expectedError) {
				t.Errorf("Expected error type %v, got %v", tt.expectedError, err)
				return
			}
		})
	}
}

func TestIntegration(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		currency string
		expected string
	}{
		{"Small amount", "1", "USD", "0.15"},
		{"Large amount", "1000", "JPY", "16290.00"},
		{"Decimal amount", "10.50", "EUR", "1.44"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := new(strings.Builder)
			args := []string{tt.input, tt.currency}
			err := run(buf, args)

			if err != nil {
				t.Errorf("Integration test failed: %v", err)
			}
			if buf.String() != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, buf.String())
			}
		})
	}
}
