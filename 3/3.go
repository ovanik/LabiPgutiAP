//go:build lab3_3

package main

import (
    "bufio"              
    "fmt"
    "os"
    "lab3/stringutils"   
)

func main() {
    reader := bufio.NewReader(os.Stdin) 

    fmt.Print("Введите строку: ")
    текст, err := reader.ReadString('\n')
    if err != nil {
        fmt.Println("Ошибка ввода:", err)
        return
    }

    текст = текст[:len(текст)-1]

    перевернуто := stringutils.Reverse(текст)

    fmt.Printf("Перевернутая строка: %s\n", перевернуто)
}
