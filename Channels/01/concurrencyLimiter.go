package main

import (
	"sync"
	"fmt"
)

type ConcurrencyLimiter struct {
	ch chan bool
}

func Constructor(maxConcurrent int) *ConcurrencyLimiter {
	return &ConcurrencyLimiter{ch: make(chan bool, maxConcurrent)}
}

func (this *ConcurrencyLimiter) Run(task func()) {
	this.ch <- true
	defer func() {
		<-this.ch
	}()
	task()
}

func main() {
	limiter := Constructor(1)
	counter := 0

	var wg sync.WaitGroup
	worker := func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			limiter.Run(func() {
				counter++
			})
		}
	}

	wg.Add(4)
	for i := 0; i < 4; i++ {
		go worker()
	}

	wg.Wait()

	fmt.Println(counter)
}