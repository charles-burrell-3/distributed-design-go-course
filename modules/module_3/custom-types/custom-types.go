package customtypes

type CustomerID int
type Temperature float64
type Account struct {
    Balance float64
}
type Customer struct {
    ID        CustomerID
    FirstName string
    LastName  string
    Active    bool
}

func (id CustomerID) IsValid() bool{
	return id > 0

}
func (t Temperature) IsFreezing() bool{
	return t <= 0
}
func (t Temperature) ToFahrenheit() float64{
	return float64((t * 9.0 / 5.0) + 32.0)
}
func (a Account) GetBalance() float64{
	return a.Balance
}
func (a *Account) Deposit(amount float64) bool{
	success := false
	if amount > 0 {
		success = true
		a.Balance += amount
	}
	return success
}
func (a *Account) Withdraw(amount float64) bool{
	withdrawn := false
	if amount > 0 && a.Balance >= amount {
		withdrawn = true
		a.Balance -= amount
	}
	return withdrawn
}
func (c *Customer) Deactivate() {
	c.Active = false
}

func (c Customer) FullName() string {
	return c.FirstName + " " + c.LastName
}