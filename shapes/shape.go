package shapes

import (
	"fmt"
	"math"
	"strings"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Height * r.Width
}
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Height + r.Width)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}
func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (t Triangle) Area() float64 {
	h := t.Perimeter() / 2
	return math.Sqrt(h * (h - t.SideC) * (h - t.SideA) * (h - t.SideB))
}
func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

func RunShapesDemo() {
	shapeList := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	fmt.Println("\n=== Shapes ===")
	for _, s := range shapeList {
		name := strings.TrimPrefix(fmt.Sprintf("%T", s), "shapes.")
		fmt.Printf("%s -> area: %.2f, perimeter: %.2f\n", name, s.Area(), s.Perimeter())
	}
}
