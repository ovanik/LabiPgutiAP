//go:build lab4_3

package main

import "fmt"

func main() {
	people := map[string]int{
		"Аня":   20,
		"Игорь": 25,
		"Маша":  30,
	}

	fmt.Println("Список людей до удаления:")
	for n, age := range people {
		fmt.Printf("имя: %s, возраст: %d\n", n, age)
	}

	var name string
	fmt.Print("\nВведите имя для удаления: ")
	fmt.Scan(&name)

	if _, exists := people[name]; exists {
		delete(people, name)
		fmt.Printf("\nУдалён: %s\n", name)
	} else {
		fmt.Printf("\nЧеловек с именем \"%s\" не найден.\n", name)
	}

	fmt.Println("\nСписок людей после удаления:")
	for n, age := range people {
		fmt.Printf("имя: %s, возраст: %d\n", n, age)
	}
}
