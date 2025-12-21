//go:build lab4_6

package main

import "fmt"

func main() {
	var n int
	fmt.Print("Введите количество элементов: ")
	fmt.Scan(&n)

	arr := make([]int, n)

	for i := 0; i < n; i++ {
		fmt.Printf("Введите число %d: ", i+1)
		fmt.Scan(&arr[i])
	}

	fmt.Println("Массив в обратном порядке:")
	for i := n - 1; i >= 0; i-- {
		fmt.Print(arr[i], " ")
	}
	fmt.Println()
}
