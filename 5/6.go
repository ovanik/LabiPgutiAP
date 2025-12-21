//go:build lab5_6

package main

import (
	"fmt"
)

type Book struct {
	title  string
	author string
	pages  int
}

func (b Book) String() string {
	return fmt.Sprintf("Название: %s, Автор: %s, Страниц: %d", b.title, b.author, b.pages)
}

func main() {
	book := Book{
		title:  "Война и мир",
		author: "Лев Толстой",
		pages:  1225,
	}

	fmt.Println(book)
}
