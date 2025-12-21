//go:build lab5_3

package main

import (
	"fmt"
	"math"
)

type Circle struct {
	radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

func main() {
	var r float64
	fmt.Print("Введите радиус круга: ")
	fmt.Scan(&r)

	circle := Circle{radius: r}

	fmt.Printf("Радиус круга: %.2f\n", circle.radius)
	fmt.Printf("Площадь круга: %.2f\n", circle.Area())
}
