package primatives

import (
	"fmt"
	"strings"
)

func FormatGreeting(name string) string {
	value := "guest"
	trimed_name := strings.TrimSpace(name)
	if len(trimed_name) > 0 {
		value = trimed_name
	}
	return fmt.Sprintf("Hello, %s!", value)
}

func HasPrefix(text string, prefix string) bool {
	hasPrefix := false
	if len(prefix) == 0 {
		hasPrefix = true
	} else if len(text) == 0 {
		hasPrefix = false
	} else {
		hasPrefix = strings.HasPrefix(text, prefix)
	}

	return hasPrefix
}

func CanAccess(authenticated bool, authorized bool) bool {
	return authenticated && authorized

}

func IsValidAge(age int) bool {
	return age >= 0 && age <= 120
}

func MaxInt(a int, b int) int {
	var maxval int = a
	if b > a {
		maxval = b
	}
	return maxval
}
func DescribeAccess(name string, authenticated bool, authorized bool) string {
	var guest_name string = "guest"
	trimmed_name := strings.TrimSpace(name)
	if len(name) > 0 && len(trimmed_name) > 0 {
		guest_name = trimmed_name
	}
	var access string = "denied"
	if authenticated && authorized {
		access = "granted"
	}
	return fmt.Sprintf("Hello, %s! Access %s.", guest_name, access)

}
