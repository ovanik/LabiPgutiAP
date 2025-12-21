//go:build lab2_5

package main

import "fmt"

type Rectangle struct {
    width  float64
    height float64
}

func (r Rectangle) Area() float64 {
    return r.width * r.height
}

func main() {
    var w, h float64
    fmt.Print("Введите ширину прямоугольника: ")
    fmt.Scan(&w)
    fmt.Print("Введите высоту прямоугольника: ")
    fmt.Scan(&h)

    rect := Rectangle{width: w, height: h}
    fmt.Println("Площадь прямоугольника:", rect.Area())
}
