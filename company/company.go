package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintln(e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintln(e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	employees := make(map[uint64]Employee)
	return &Company{employees: employees}
}
func (c *Company) AddEmployee(id uint64, e Employee) error {
	_, exists := c.employees[id]
	if exists {
		return fmt.Errorf("employee ID already exists")
	}
	c.employees[id] = e
	return nil

}

func (c *Company) ListEmployees() {
	for _, employee := range c.employees {
		fmt.Print(employee.GetDetails())
	}
}
