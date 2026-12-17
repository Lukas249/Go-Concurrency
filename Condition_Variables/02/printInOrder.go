package main

import (
	"sync"
	"fmt"
)

type Foo struct {
	mu sync.Mutex
	cond *sync.Cond
	calls int
}

func Constructor() *Foo {
	foo := &Foo{}
	foo.cond = sync.NewCond(&foo.mu)
	return foo
}

func (this *Foo) First(printFirst func()) {
	// printFirst() outputs "first". Do not change or remove this line.
	printFirst()

	this.mu.Lock()
	this.calls++
	this.mu.Unlock()

	this.cond.Broadcast()
}

func (this *Foo) Second(printSecond func()) {

	// printSecond() outputs "second". Do not change or remove this line.
	this.mu.Lock()
	for this.calls != 1 {
		this.cond.Wait()
	}
	this.mu.Unlock()

	printSecond()

	this.mu.Lock()
	this.calls++
	this.mu.Unlock()

	this.cond.Broadcast()
	
}

func (this *Foo) Third(printThird func()) {
	this.mu.Lock()
	for this.calls != 2 {
		this.cond.Wait()
	}
	this.mu.Unlock()

	printThird()
}

func main() {
	foo := Constructor()
	output := ""

	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		foo.Third(func() { output += "third" })
	}()
	go func() {
		defer wg.Done()
		foo.Second(func() { output += "second" })
	}()
	go func() {
		defer wg.Done()
		foo.First(func() { output += "first" })
	}()

	wg.Wait()

	// The synchronization enforces the order First, Second, Third,
	// so this always prints firstsecondthird.
	fmt.Println(output)
}