//go:build lab5_4

package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
}

type Circle struct {
	radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

type Rectangle struct {
	width, height float64
}

func (r Rectangle) Area() float64 {
	return r.width * r.height
}

func main() {
	var r float64
	fmt.Print("Введите радиус круга: ")
	fmt.Scan(&r)
	circle := Circle{radius: r}

	var w, h float64
	fmt.Print("Введите длину прямоугольника: ")
	fmt.Scan(&w)
	fmt.Print("Введите ширину прямоугольника: ")
	fmt.Scan(&h)
	rectangle := Rectangle{width: w, height: h}

	shapes := []Shape{circle, rectangle}

	for i, shape := range shapes {
		fmt.Printf("Фигура %d, площадь: %.2f\n", i+1, shape.Area())
	}
}
