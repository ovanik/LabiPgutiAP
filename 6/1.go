//go:build lab6_1

package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {

	go func() {
		time.Sleep(300 * time.Millisecond) 
		result := 1
		for i := 1; i <= 5; i++ {
			result *= i
			time.Sleep(100 * time.Millisecond) 
		}
		fmt.Println("Факториал 5 =", result)
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		sum := 0
		for i := 1; i <= 10; i++ {
			sum += i
			time.Sleep(80 * time.Millisecond)
		}
		fmt.Println("Сумма 1..10 =", sum)
	}()

	go func() {
		rand.Seed(time.Now().UnixNano())
		for i := 1; i <= 5; i++ {
			n := rand.Intn(100)
			fmt.Println("Случайное число:", n)
			time.Sleep(150 * time.Millisecond)
		}
	}()

	time.Sleep(2 * time.Second)
}
