package cleancode

import "strings"
import "fmt"

type Customer struct {
    Name   string
    Email  string
    Age    int
    Active bool
}

func ProcessCustomer(c Customer) string {
    name := strings.TrimSpace(c.Name)
    email := strings.TrimSpace(c.Email)
	result := "Invalid customer"
	if validateCustomer(name, email, c.Age){
		result = fmt.Sprintf("%s %s customer: %s", activeStatus(c), ageStatus(c), name)
	}
	return result
}

func ageStatus(c Customer) string {
	status := "minor"
	if c.Age >= 18{
		status =  "adult"
	}
	return status	
}
func activeStatus(c Customer) string {
	status := "Inactive"
	if c.Active{
		status = "Active"
	}
	return status
}
func validateName(name string) bool {
	return name != ""
}
func validateEmail(email string) bool{
	return strings.Contains(email, "@")
}
func validateAge(age int) bool {
	return age >= 0 && age <= 120
}
func validateCustomer(name, email string, age int) bool {
	return validateName(name) && validateEmail(email) && validateAge(age)
}