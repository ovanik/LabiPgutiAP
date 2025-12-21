//go:build lab5_2

package main

import "fmt"

type Person struct {
	name string
	age  int
}

func (p Person) Info() {
	fmt.Printf("Имя: %s, Возраст: %d\n", p.name, p.age)
}

func (p *Person) Birthday() {
	p.age += 1
}

func main() {
	people := []Person{
		{name: "Аня", age: 20},
		{name: "Игорь", age: 25},
		{name: "Маша", age: 30},
	}

	fmt.Println("Список людей:")
	for i, person := range people {
		fmt.Printf("%d. ", i+1)
		person.Info()
	}

	var choice int
	fmt.Print("\nВведите номер человека, у которого день рождения: ")
	fmt.Scan(&choice)

	if choice >= 1 && choice <= len(people) {
		people[choice-1].Birthday()
		fmt.Println("\nПосле дня рождения:")
		people[choice-1].Info()
	} else {
		fmt.Println("Некорректный выбор!")
	}
}
