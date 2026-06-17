package main

import (
	"fmt"
	"sync"
	"time"

	//"golang.org/x/sync/errgroup"
)

func ProcessLog(id int, keyword string, ch chan int, wg *sync.WaitGroup) {
	fmt.Printf("Worker [%d] starting search for [%s]\n", id, keyword)

	//Simulate log procesing with sleep.
	time.Sleep(time.Duration(id) * time.Second)

	result := id * 2 // Simulated result based on worker ID.
	ch <- result
	wg.Done()
}

func main() {
	var wg sync.WaitGroup

	res := make(chan int, 10)
	keywords := []string{"error", "warning", "info", "debug", "trace", "fatal", "critical", "notice", "alert", "emergency"}

	// Start workers.
	for i, key := range keywords {
		wg.Add(1)
		go ProcessLog(i, key, res, &wg)
	}

	//Close channel when workers are done.
	go func() {
		wg.Wait()
		close(res)
	}()

	//Collect results.
	total := 0
	for count := range res {
		total += count
	}
	fmt.Printf("Total count: %d\n", total)
}
