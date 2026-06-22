package logger

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

func ProcessLog(id int, keyword string, ch chan int, ctx context.Context) error {
	fmt.Printf("Worker [%d] starting search for [%s]\n", id, keyword)

	//Simulate log procesing with sleep.
	select {
	case <-time.After(time.Duration(id+1) * time.Second):
		// Simulated processing time based on worker ID.
	case <-ctx.Done():
		fmt.Printf("Worker [%d] aborting\n", id)
		return ctx.Err()
	}

	ch <- id * 2 // Simulated result based on worker ID.

	if keyword == "emergency" {
		return fmt.Errorf("halt: emergency status detected")
	}
	return nil
}

func main() {
	// Create base context with timeout to ensure all operations don't exceed limit.
	baseCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	g, ctx := errgroup.WithContext(baseCtx)

	defer cancel() // Ensure resources are cleaned up.

	res := make(chan int, 10)
	keywords := []string{"error", "warning", "info", "debug", "trace", "fatal", "critical", "notice", "alert", "emergency"}

	// Start workers.
	for i, key := range keywords {
		i, key := i, key // Shadow variables to capture current state
		g.Go(func() error {
			return ProcessLog(i, key, res, ctx)
		})
	}

	// Close the result channel when all workers are done.
	go func() {
		if err := g.Wait(); err != nil {
			fmt.Printf("Error occurred: %v\n", err)
		}
		close(res)
	}()

	//Collect results.
	total := 0
	for count := range res {
		total += count
	}

	// Wait for all goroutines to finish and check for errors.
	if err := g.Wait(); err != nil {
		fmt.Printf("Error occured: %v\n", err)
	}

	fmt.Printf("Total count: %d\n", total)

}
