//go:build lab6_4

package main

import (
	"fmt"
	"sync"
)

func main() {

	var counter int
	var mutex sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			mutex.Lock()
			counter++
			fmt.Printf("Горутина %d: счетчик = %d\n", id, counter)
			mutex.Unlock()
		}(i)
	}

	wg.Wait()
	fmt.Println("Итог:", counter)
}