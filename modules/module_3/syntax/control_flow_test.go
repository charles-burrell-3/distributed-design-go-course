package syntax

import "testing"

func TestSumTo(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{"single number", 1, 1},
		{"small sequence", 5, 15},
		{"larger sequence", 10, 55},
		{"zero", 0, 0},
		{"negative number", -5, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := SumTo(test.input)

			if actual != test.expected {
				t.Errorf(
					"SumTo(%d): expected %d, got %d",
					test.input,
					test.expected,
					actual,
				)
			}
		})
	}
}

func TestCountPositive(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"all positive", []int{1, 2, 3, 4}, 4},
		{"all negative", []int{-1, -2, -3}, 0},
		{"mixed values", []int{-1, 0, 2, 3, -4}, 2},
		{"empty slice", []int{}, 0},
		{"nil slice", nil, 0},
		{"single positive", []int{5}, 1},
		{"single zero", []int{0}, 0},
		{"single negative", []int{-5}, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := CountPositive(test.input)

			if actual != test.expected {
				t.Errorf(
					"CountPositive(%v): expected %d, got %d",
					test.input,
					test.expected,
					actual,
				)
			}
		})
	}
}

func TestIsValidStatus(t *testing.T) {
	tests := []struct {
		status   string
		expected bool
	}{
		{"pending", true},
		{"active", true},
		{"inactive", true},
		{"", false},
		{"unknown", false},
		{"completed", false},
		{"Pending", false},
		{"ACTIVE", false},
		{" pending", false},
		{"inactive ", false},
	}

	for _, test := range tests {
		t.Run(test.status, func(t *testing.T) {
			actual := IsValidStatus(test.status)

			if actual != test.expected {
				t.Errorf(
					"IsValidStatus(%q): expected %t, got %t",
					test.status,
					test.expected,
					actual,
				)
			}
		})
	}
}
