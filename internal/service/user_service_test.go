package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "Birthday has already occurred this year",
			dob:      now.AddDate(-25, -1, 0), // 25 years and 1 month ago
			expected: 25,
		},
		{
			name:     "Birthday has not occurred yet this year",
			dob:      now.AddDate(-25, 1, 0), // 25 years ago, but birthday is next month
			expected: 24,
		},
		{
			name:     "Birthday is today",
			dob:      now.AddDate(-25, 0, 0), // Exactly 25 years ago today
			expected: 25,
		},
		{
			name:     "Born exactly 1 year ago today",
			dob:      now.AddDate(-1, 0, 0),
			expected: 1,
		},
		{
			name:     "Born 1 year ago, birthday tomorrow",
			dob:      now.AddDate(-1, 0, 1),
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := CalculateAge(tt.dob)
			if actual != tt.expected {
				t.Errorf("CalculateAge(%v) = %d; expected %d", tt.dob, actual, tt.expected)
			}
		})
	}
}
