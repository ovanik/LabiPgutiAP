//go:build lab2_4

package main

import (
    "bufio"
    "fmt"
    "os"
    "unicode/utf8"
)

func main() {
    fmt.Print("Введите предложение: ")
    text, _ := bufio.NewReader(os.Stdin).ReadString('\n')

    fmt.Println("Длина строки (включая пробелы):", utf8.RuneCountInString(text)-1)
}
