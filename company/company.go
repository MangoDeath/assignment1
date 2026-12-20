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

type PartTimeEmployee struct {
    ID          uint64
    Name        string
    HourlyRate  float64
    HoursWorked float64
}



func (e FullTimeEmployee) GetDetails() string {
    return fmt.Sprintf("ID: %d, Name: %s, Monthly salary: %.2f",
        e.ID, e.Name, e.MonthlySalary)
}

func (e PartTimeEmployee) GetDetails() string {
    salary := e.HourlyRate * e.HoursWorked

    return fmt.Sprintf("ID: %d, Name: %s, Salary: %.2f",
        e.ID, e.Name, salary)
}




type Company struct {
    employees map[uint64]Employee
}

func NewCompany() *Company {
    return &Company{
        employees: make(map[uint64]Employee),
    }
}


func (c *Company) AddEmployee(id uint64, e Employee) error {
    if _, exists := c.employees[id]; exists {
        return fmt.Errorf("employee already exists")
    }

    c.employees[id] = e
    return nil
}


func (c *Company) ListEmployees() {
    for _, employee := range c.employees {
        fmt.Println(employee.GetDetails())
    }
}
