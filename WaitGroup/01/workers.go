package main

import (
	"fmt"
	"sync"
	"time"
)

type Job struct {
	ID int
	Number int
}

type Result struct {
	JobID int
	WorkerID int
	Output int
}

func worker(id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	
	for job := range jobs {
		fmt.Printf("Worker %v takes task %v\n", id, job.ID)
		time.Sleep(time.Second)
		results <- Result{job.ID, id, job.Number * job.Number}
	}
}

func main() {
	jobs := make(chan Job, 10)
	results := make(chan Result, 10)

	wg := sync.WaitGroup{}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}

	for i := range 10 {
		jobs <- Job{i, i}
	}

	close(jobs)

	wg.Wait()

	close(results)

	for result := range results {
		fmt.Println(result)
	}
}