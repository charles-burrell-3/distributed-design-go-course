package datastructures

import (
	"fmt"
)

type Person struct {
	Name string
	Age  int
}

func SumArray(values [5]int) int {
	sum := 0
	for _, v := range values {
		sum += v
	}
	return sum
}
func ContainsArrayValue(values [5]int, target int) bool {
	contains := false
	for _, value := range values {
		if value == target {
			contains = true
			break
		}
	}
	return contains
}
func FilterPositive(values []int) []int {
	output := make([]int, 0)
	for _, value := range values {
		if value > 0 {
			output = append(output, value)
		}
	}
	return output
}
func AppendValue(values []int, value int) []int {
	return append(values, value)
}
func CountWords(words []string) map[string]int {
	output := make(map[string]int)
	for _, word := range words {
		output[word] += 1
	}
	return output
}
func GetMapValue(values map[string]int, key string) (int, bool) {
	value, ok := 0, false
	if values != nil {
		value, ok = values[key]
	}
	return value, ok
}
func CreatePerson(name string, age int) Person {
	return Person{
		Name: name,
		Age:  age,
	}
}
func IsAdult(person Person) bool {
	return person.Age >= 18

}
func FormatPerson(person Person) string {
	/*
			Name: Alice, Age: 30
			 - Replace `Alice` with the person's actual name.
		- Replace `30` with the person's actual age.
		- Do not add additional text, whitespace, or punctuation.
	*/
	return fmt.Sprintf("Name: %s, Age: %d", person.Name, person.Age)
}
