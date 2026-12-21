package syntax

func SumTo(n int) int {
	// TODO: Implement this function.
	// Returns the sum of all integers from 1 through n. Returns 0 when n is less than 1.
	var result int = 0
	if n >= 0 {
		for i := 1; i <= n; i++ {
			result += i
		}
	}
	return result

}

func CountPositive(values []int) int {
	// TODO: Implement this function.
	//Returns the number of values greater than zero in the supplied slice.
	var count = 0
	for _, value := range values {
		if value > 0 {
			count++
		}
	}
	return count
}

func IsValidStatus(status string) bool {
	// TODO: Implement this function.
	// Returns true only for pending, active, and inactive.
	var isValid = false
	if status == "pending" || status == "active" || status == "inactive" {
		isValid = true
	}
	return isValid
}
