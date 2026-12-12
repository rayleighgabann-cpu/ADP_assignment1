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

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("[FT] ID: %d, Name: %s, Salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	total := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf("[PT] ID: %d, Name: %s, Rate: %.2f, Hours: %.2f, Total: %.2f", p.ID, p.Name, p.HourlyRate, p.HoursWorked, total)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.Employees) == 0 {
		fmt.Println("No employees found.")
		return
	}
	for _, emp := range c.Employees {
		fmt.Println(emp.GetDetails())
	}
}

func RunDemo() {
	comp := NewCompany()

	if err := comp.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Alice", MonthlySalary: 5000}); err != nil {
		fmt.Println("Error:", err)
	}
	if err := comp.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Bob", HourlyRate: 20, HoursWorked: 100}); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println("=== Employee List ===")
	comp.ListEmployees()
}
