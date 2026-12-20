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




func CompanyMenu(comp *Company) {
    for {
        fmt.Println("======= COMPANY MENU =======")
        fmt.Println("1. Add full-time employee")
        fmt.Println("2. Add part-time employee")
        fmt.Println("3. List employees")
        fmt.Println("0. Back")

        var choice int
        fmt.Scan(&choice)

        switch choice {
        case 1:
            var e FullTimeEmployee

            fmt.Print("Enter ID: ")
            fmt.Scan(&e.ID)

            fmt.Print("Enter name: ")
            fmt.Scan(&e.Name)

            fmt.Print("Enter monthly salary: ")
            fmt.Scan(&e.MonthlySalary)

            err := comp.AddEmployee(e.ID, e)

            if err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Employee added successfully!")
            }

        case 2:
            var e PartTimeEmployee

            fmt.Print("Enter ID: ")
            fmt.Scan(&e.ID)

            fmt.Print("Enter name: ")
            fmt.Scan(&e.Name)

            fmt.Print("Enter hourly rate: ")
            fmt.Scan(&e.HourlyRate)

            fmt.Print("Enter hours worked: ")
            fmt.Scan(&e.HoursWorked)

            err := comp.AddEmployee(e.ID, e)

            if err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Employee added successfully!")
            }

        case 3:
            comp.ListEmployees()

        case 0:
            return

        default:
            fmt.Println("Invalid choice!")
        }
    }
}