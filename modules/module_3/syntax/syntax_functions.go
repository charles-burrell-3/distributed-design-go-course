package syntax

func Greeting(name string) string {
	return "Hello, " + name + "!"
}

func Add(a, b int) int {
	return a + b
}
func IsAdult(age int) bool {
	return age > 17
}

func ClassifyScore(score int) string {
	var classification string
	if score > 100 || score < 0 {
		classification = "invalid"
	}
	if score >= 90 && score <= 100 {
		classification = "excellent"
	} else if score >= 70 && score < 90 {
		classification = "good"
	} else if score >= 50 && score < 70 {
		classification = "pass"
	} else if score < 50 && score >= 0 {
		classification = "fail"
	}
	return classification
}
