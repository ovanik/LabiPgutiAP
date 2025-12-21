//go:build lab4_5

package main

import "fmt"

func main() {
	var n int
	sum := 0

	fmt.Print("Сколько будет чисел: ")
	fmt.Scan(&n)

	for i := 1; i <= n; i++ {
		var x int
		fmt.Printf("Введите число %d: ", i)
		fmt.Scan(&x)
		sum += x
	}

	fmt.Println("Сумма чисел =", sum)
}
