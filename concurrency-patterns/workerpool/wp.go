package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	for job := range jobs {
		fmt.Printf("worker %d is processing %d\n", id, job)
		time.Sleep(100 * time.Millisecond)
		fmt.Println("100 ms delay")
		results <- job * job * job
	}
	wg.Done()
}

func main() {
	numJobs := 30
	numWorkers := 5

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(i+1, jobs, results, &wg)
	}
	for i := 1; i <= numJobs; i++ {
		jobs <- i
	}
	close(jobs)
	go func() {
		wg.Wait()
		close(results)
	}()
	for result := range results {
		fmt.Printf("result: %d\n", result)
	}
}
