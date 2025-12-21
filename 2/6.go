//go:build lab2_6

package main

import "fmt"

func average() {
  fmt.Print("Введите два числа через пробел: ")
  a := 10
  b := 15

  fmt.Scan(&a, &b)

  avg := float64(a+b) / 2.0
  fmt.Printf("Среднее значение = %.2f\n", avg)
}

func main() {

  average() // вызываем функцию
}
