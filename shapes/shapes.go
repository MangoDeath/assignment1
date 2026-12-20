



package shapes

import (
    "fmt"
    "math"
)

type Shape interface {
    Area() float64
    Perimeter() float64
}

type Rectangle struct {
    Width  float64
    Height float64
}

type Circle struct {
    Radius float64
}

type Square struct {
    Side float64
}

type Triangle struct {
    SideA float64
    SideB float64
    SideC float64
}

// Rectangle
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

// Circle
func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
    return 2 * math.Pi * c.Radius
}

// Square
func (s Square) Area() float64 {
    return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
    return 4 * s.Side
}

// Triangle
func (t Triangle) Area() float64 {
    s := (t.SideA + t.SideB + t.SideC) / 2

    return math.Sqrt(s * (s - t.SideA) * (s - t.SideB) * (s - t.SideC))
}

func (t Triangle) Perimeter() float64 {
    return t.SideA + t.SideB + t.SideC
}

func ShapesMenu() {
    var rectangle Rectangle
    var circle Circle
    var square Square
    var triangle Triangle

    fmt.Println("======= SHAPES MENU =======")

    fmt.Println("Rectangle:")
    fmt.Print("Enter width: ")
    fmt.Scan(&rectangle.Width)
    fmt.Print("Enter height: ")
    fmt.Scan(&rectangle.Height)

    fmt.Println("Circle:")
    fmt.Print("Enter radius: ")
    fmt.Scan(&circle.Radius)

    fmt.Println("Square:")
    fmt.Print("Enter side: ")
    fmt.Scan(&square.Side)

    fmt.Println("Triangle:")
    fmt.Print("Enter side A: ")
    fmt.Scan(&triangle.SideA)
    fmt.Print("Enter side B: ")
    fmt.Scan(&triangle.SideB)
    fmt.Print("Enter side C: ")
    fmt.Scan(&triangle.SideC)

    shapes := []Shape{
        rectangle,
        circle,
        square,
        triangle,
    }

    fmt.Println("======= RESULTS =======")

    for _, shape := range shapes {
        fmt.Printf("%T Area: %.2f Perimeter: %.2f\n",
            shape, shape.Area(), shape.Perimeter())
    }
}