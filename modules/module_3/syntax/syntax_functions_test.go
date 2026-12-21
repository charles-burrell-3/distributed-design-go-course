package syntax

import "testing"

func TestGreeting(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"named greeting", "Alex", "Hello, Alex!"},
		{"another name", "Morgan", "Hello, Morgan!"},
		{"empty name", "", "Hello, !"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := Greeting(test.input)

			if actual != test.expected {
				t.Errorf("expected %q, got %q", test.expected, actual)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		a        int
		b        int
		expected int
	}{
		{"positive numbers", 2, 3, 5},
		{"negative numbers", -2, -3, -5},
		{"mixed numbers", -2, 5, 3},
		{"zero values", 0, 0, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := Add(test.a, test.b)

			if actual != test.expected {
				t.Errorf("expected %d, got %d", test.expected, actual)
			}
		})
	}
}

func TestIsAdult(t *testing.T) {
	tests := []struct {
		age      int
		expected bool
	}{
		{17, false},
		{18, true},
		{19, true},
		{0, false},
		{-1, false},
	}

	for _, test := range tests {
		actual := IsAdult(test.age)

		if actual != test.expected {
			t.Errorf("age %d: expected %t, got %t",
				test.age, test.expected, actual)
		}
	}
}

func TestClassifyScore(t *testing.T) {
	tests := []struct {
		score    int
		expected string
	}{
		{100, "excellent"},
		{90, "excellent"},
		{89, "good"},
		{70, "good"},
		{69, "pass"},
		{50, "pass"},
		{49, "fail"},
		{0, "fail"},
		{-1, "invalid"},
		{101, "invalid"},
	}

	for _, test := range tests {
		actual := ClassifyScore(test.score)

		if actual != test.expected {
			t.Errorf("score %d: expected %q, got %q",
				test.score, test.expected, actual)
		}
	}
}
