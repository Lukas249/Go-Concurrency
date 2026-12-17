package main

import (
	"sync"
	"fmt"
)	

type ThreadSafeInventory struct {
	mu sync.Mutex
	stock int
}

func Constructor(initialStock int) *ThreadSafeInventory {
	return &ThreadSafeInventory{stock: initialStock}
}

func (this *ThreadSafeInventory) TryPurchase(
	quantity int,
	onPurchased func(),
) bool {
	this.mu.Lock()

	purchased := false

	if this.stock >= quantity {
		this.stock -= quantity
		purchased = true
	}

	this.mu.Unlock()

	if purchased {
		onPurchased()
	}

	return purchased
}

func (this *ThreadSafeInventory) Restock(quantity int) {
	this.mu.Lock()
	this.stock += quantity
	this.mu.Unlock()
}

func (this *ThreadSafeInventory) Available() int {
	this.mu.Lock()
	defer this.mu.Unlock()
	return this.stock
}

func main() {
	inventory := Constructor(1000)
	callbackCalls := make([]int, 2)

	var wg sync.WaitGroup
	wg.Add(2)
	for t := 0; t < 2; t++ {
		buyerId := t
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				inventory.Restock(3)
				inventory.TryPurchase(2, func() {
					callbackCalls[buyerId]++
				})
			}
		}()
	}
	wg.Wait()

	// Each goroutine restocks 3 units before purchasing 2, so no purchase is
	// ever rejected and this always prints 1000.
	fmt.Println(callbackCalls[0] + callbackCalls[1])

	// Each iteration adds 3 units and removes 2, so this always prints 2000.
	fmt.Println(inventory.Available())
}