//go:build lab6_5

package main

import (
	"fmt"
	"sync"
)

func main() {

	jobs := make(chan string, 3)
	var wg sync.WaitGroup

	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobs {
				runes := []rune(job)
				for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
					runes[i], runes[j] = runes[j], runes[i]
				}
				fmt.Printf("Воркер %d: %s -> %s\n", id, job, string(runes))
			}
		}(i)
	}

	words := []string{"hello", "world", "go"}
	for _, word := range words {
		jobs <- word
	}
	close(jobs)

	wg.Wait()
}