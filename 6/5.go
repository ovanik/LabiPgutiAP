
//go:build lab6_5

package main

import "fmt"

func main() {

	ch := make(chan struct {
		a, b int
		op   string
	})

	go func() {
		for task := range ch {
			switch task.op {
			case "+":
				fmt.Printf("%d + %d = %d\n", task.a, task.b, task.a+task.b)
			case "-":
				fmt.Printf("%d - %d = %d\n", task.a, task.b, task.a-task.b)
			case "*":
				fmt.Printf("%d * %d = %d\n", task.a, task.b, task.a*task.b)
			case "/":
				if task.b != 0 {
					fmt.Printf("%d / %d = %d\n", task.a, task.b, task.a/task.b)
				}
			}
		}
	}()

	ch <- struct {
		a, b int
		op   string
	}{10, 5, "+"}

	ch <- struct {
		a, b int
		op   string
	}{20, 4, "*"}

		ch <- struct {
		a, b int
		op   string
	}{30, 3, "/"}

		ch <- struct {
		a, b int
		op   string
	}{40, 2, "-"}

	close(ch)
}