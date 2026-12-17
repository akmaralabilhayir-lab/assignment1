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
	return fmt.Sprintf(
		"Full-time employee: ID=%d, Name=%s, Monthly salary=%.2f",
		e.ID,
		e.Name,
		e.MonthlySalary,
	)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"Part-time employee: ID=%d, Name=%s, Hourly rate=%.2f, Hours worked=%.2f",
		e.ID,
		e.Name,
		e.HourlyRate,
		e.HoursWorked,
	)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, employee Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.employees[id] = employee
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees")
		return
	}

	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}
