package main

import (
	"fmt"
	"sync"
	"time"
)

// fibonacci sends n Fibonacci numbers to a channel then closes it.
func fibonacci(n int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		a, b := 0, 1
		for i := 0; i < n; i++ {
			ch <- a
			a, b = b, a+b
		}
	}()
	return ch
}

// worker simulates doing work and reports completion via WaitGroup.
func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Duration(id*10) * time.Millisecond)
	fmt.Printf("worker %d done\n", id)
}

// fanOut launches goroutines and collects results via a channel.
func fanOut(inputs []string) []string {
	results := make(chan string, len(inputs))
	var wg sync.WaitGroup

	for i, s := range inputs {
		wg.Add(1)
		go func(i int, s string) {
			defer wg.Done()
			results <- fmt.Sprintf("[%d] processed: %s", i, s)
		}(i, s)
	}

	wg.Wait()
	close(results)

	out := make([]string, 0, len(inputs))
	for r := range results {
		out = append(out, r)
	}
	return out
}

func main() {
	// Generator pattern
	fmt.Print("Fibonacci: ")
	for v := range fibonacci(8) {
		fmt.Print(v, " ")
	}
	fmt.Println()

	// WaitGroup
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}
	wg.Wait()
	fmt.Println("all workers done")

	// select with timeout
	ch := make(chan string, 1)
	go func() {
		time.Sleep(50 * time.Millisecond)
		ch <- "result"
	}()

	select {
	case r := <-ch:
		fmt.Println("got:", r)
	case <-time.After(200 * time.Millisecond):
		fmt.Println("timed out")
	}

	// Fan-out
	results := fanOut([]string{"alpha", "beta", "gamma"})
	for _, r := range results {
		fmt.Println(r)
	}
}
