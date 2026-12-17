package main

import (
	"sync"
	"fmt"
)

type VersionedSignal struct {
	mu sync.Mutex
	cond *sync.Cond
	version int
}

func Constructor() *VersionedSignal {
	vs := &VersionedSignal{version: 0}
	vs.cond = sync.NewCond(&vs.mu)
	return vs
}

func (this *VersionedSignal) CurrentVersion() int {
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.version
}

func (this *VersionedSignal) AwaitNext(observedVersion int) int {
	this.mu.Lock()
	defer this.mu.Unlock()

	for this.version <= observedVersion {
		this.cond.Wait()
	}

	return this.version
}

func (this *VersionedSignal) Signal() {
	this.mu.Lock()
	this.version++
	this.cond.Broadcast()
	this.mu.Unlock()
}

func main() {
	signal := Constructor()

	var wg sync.WaitGroup
	signaler := func() {
		defer wg.Done()
		for i := 0; i < 500; i++ {
			signal.Signal()
		}
	}

	wg.Add(2)
	go signaler()
	go signaler()

	wg.Wait()

	fmt.Println(signal.AwaitNext(999))
}