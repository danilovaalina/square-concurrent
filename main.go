package main

import (
	"fmt"
	"sync"
)

func main() {
	numbers := []int{2, 4, 6, 8, 10}
	results := make([]int, len(numbers))

	var wg sync.WaitGroup

	wg.Add(len(numbers))
	for i, num := range numbers {
		go func() {
			defer wg.Done()

			results[i] = num * num
		}()
	}

	wg.Wait()

	for _, result := range results {
		fmt.Println(result)
	}
}
