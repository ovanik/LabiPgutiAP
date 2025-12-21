//go:build lab4_1

package main

import "fmt"

func main() {
	people := map[string]int{
		"Аня":   20,
		"Игорь": 25,
		"Маша":  30,
	}

	fmt.Println("Текущий список людей:")
	for n, a := range people {
		fmt.Printf("имя: %s, возраст: %d\n", n, a)
	}

	var name string
	var age int

	fmt.Print("\nВведите имя нового человека: ")
	fmt.Scanln(&name)

	fmt.Print("Введите возраст нового человека: ")
	fmt.Scanln(&age)

	people[name] = age

	fmt.Println("\nОбновлённый список людей:")
	for n, a := range people {
		fmt.Printf("имя: %s, возраст: %d\n", n, a)
	}
}
