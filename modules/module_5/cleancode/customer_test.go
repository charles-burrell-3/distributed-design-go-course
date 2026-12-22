package cleancode

import "testing"

func TestProcessCustomer(t *testing.T) {
	tests := []struct {
		name     string
		customer Customer
		expected string
	}{
		{
			name: "active adult customer",
			customer: Customer{
				Name:   "Alice",
				Email:  "alice@example.com",
				Age:    30,
				Active: true,
			},
			expected: "Active adult customer: Alice",
		},
		{
			name: "active minor customer",
			customer: Customer{
				Name:   "Bob",
				Email:  "bob@example.com",
				Age:    17,
				Active: true,
			},
			expected: "Active minor customer: Bob",
		},
		{
			name: "inactive adult customer",
			customer: Customer{
				Name:   "Charlie",
				Email:  "charlie@example.com",
				Age:    45,
				Active: false,
			},
			expected: "Inactive adult customer: Charlie",
		},
		{
			name: "inactive minor customer",
			customer: Customer{
				Name:   "Diana",
				Email:  "diana@example.com",
				Age:    12,
				Active: false,
			},
			expected: "Inactive minor customer: Diana",
		},
		{
			name: "name is trimmed",
			customer: Customer{
				Name:   "  Alice Smith  ",
				Email:  "alice@example.com",
				Age:    30,
				Active: true,
			},
			expected: "Active adult customer: Alice Smith",
		},
		{
			name: "blank name",
			customer: Customer{
				Name:   "   ",
				Email:  "alice@example.com",
				Age:    30,
				Active: true,
			},
			expected: "Invalid customer",
		},
		{
			name: "empty name",
			customer: Customer{
				Name:   "",
				Email:  "alice@example.com",
				Age:    30,
				Active: true,
			},
			expected: "Invalid customer",
		},
		{
			name: "empty email",
			customer: Customer{
				Name:   "Alice",
				Email:  "",
				Age:    30,
				Active: true,
			},
			expected: "Invalid customer",
		},
		{
			name: "blank email",
			customer: Customer{
				Name:   "Alice",
				Email:  "   ",
				Age:    30,
				Active: true,
			},
			expected: "Invalid customer",
		},
		{
			name: "email without at sign",
			customer: Customer{
				Name:   "Alice",
				Email:  "alice.example.com",
				Age:    30,
				Active: true,
			},
			expected: "Invalid customer",
		},
		{
			name: "email with surrounding whitespace",
			customer: Customer{
				Name:   "Alice",
				Email:  "  alice@example.com  ",
				Age:    30,
				Active: true,
			},
			expected: "Active adult customer: Alice",
		},
		{
			name: "age is zero",
			customer: Customer{
				Name:   "Alice",
				Email:  "alice@example.com",
				Age:    0,
				Active: true,
			},
			expected: "Active minor customer: Alice",
		},
		{
			name: "age is 120",
			customer: Customer{
				Name:   "Alice",
				Email:  "alice@example.com",
				Age:    120,
				Active: true,
			},
			expected: "Active adult customer: Alice",
		},
		{
			name: "negative age",
			customer: Customer{
				Name:   "Alice",
				Email:  "alice@example.com",
				Age:    -1,
				Active: true,
			},
			expected: "Invalid customer",
		},
		{
			name: "age greater than 120",
			customer: Customer{
				Name:   "Alice",
				Email:  "alice@example.com",
				Age:    121,
				Active: true,
			},
			expected: "Invalid customer",
		},
		{
			name: "invalid name takes precedence",
			customer: Customer{
				Name:   "",
				Email:  "",
				Age:    -1,
				Active: true,
			},
			expected: "Invalid customer",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := ProcessCustomer(test.customer)

			if actual != test.expected {
				t.Errorf(
					"ProcessCustomer() = %q, expected %q",
					actual,
					test.expected,
				)
			}
		})
	}
}