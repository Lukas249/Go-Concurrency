package main

import (
	"fmt"
	"sync"
)

type BankAccount struct {
	mu sync.Mutex
	balance int64
}

func Constructor(initialBalance int64) *BankAccount {
	return &BankAccount{balance: initialBalance}
}

func (this *BankAccount) Deposit(amount int64) {
	this.mu.Lock()
	this.balance += amount
	this.mu.Unlock()
}

func (this *BankAccount) Withdraw(amount int64) bool {
	this.mu.Lock()
	defer this.mu.Unlock()

	if amount > this.balance {
		return false
	}

	this.balance -= amount
	
	return true
}

func (this *BankAccount) GetBalance() int64 {
	this.mu.Lock()
	defer this.mu.Unlock()

	return this.balance
}

func main() {
	account := Constructor(100000)

	var wg sync.WaitGroup
	customer := func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			account.Deposit(7)
			account.Withdraw(5)
		}
	}

	wg.Add(2)
	go customer()
	go customer()

	wg.Wait()

	fmt.Println(account.GetBalance())
}