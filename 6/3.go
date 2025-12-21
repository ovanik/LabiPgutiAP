//go:build lab6_3

package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {

	numCh := make(chan int)
	msgCh := make(chan string)

	go func() {
		rand.Seed(time.Now().UnixNano())
		for i := 0; i < 5; i++ {
			time.Sleep(150 * time.Millisecond) 
			num := rand.Intn(100)
			numCh <- num
		}
		close(numCh)
	}()

	go func() {
		for num := range numCh {
			time.Sleep(100 * time.Millisecond)
			if num%2 == 0 {
				msgCh <- fmt.Sprintf("%d — четное", num)
			} else {
				msgCh <- fmt.Sprintf("%d — нечетное", num)
			}
		}
		close(msgCh)
	}()

	for {
		select {
		case msg, ok := <-msgCh:
			if !ok {
				return 
			}
			fmt.Println(msg)

		default:
			time.Sleep(50 * time.Millisecond)
		}
	}
}
