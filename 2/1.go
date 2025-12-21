//go:build lab2_1
 
package main

import "fmt"

func main() {
    var num int
    fmt.Print("Введите число: ")
    fmt.Scan(&num)

    if num%2 == 0 {
        fmt.Println("Число четное")
    } else {
        fmt.Println("Число нечетное")
    }
}
