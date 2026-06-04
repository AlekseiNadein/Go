package main

// Дополнение 1, без мьютекса.

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

type Order struct {
	ID     int
	Amount int
}

type Stats struct {
	ProcessedCount int
	TotalAmount    int
	BigOrdersCount int
}

func generateOrders(count int) []Order {
	Orders := make([]Order, count, count)
	for i := 0; i < count; i++ {
		Orders[i].ID = i + 1
		Orders[i].Amount = rand.IntN(9901) + 100
	}
	return Orders
}

func processOrder(order Order) {
	time.Sleep(time.Millisecond * time.Duration(rand.IntN(10)))
}

func main() {
	const ordersCount = 1000
	const useMutex = false

	Orders := generateOrders(ordersCount)

	var stats Stats
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < ordersCount; i++ {

		wg.Add(1)

		go func(order Order) {
			defer wg.Done()

			processOrder(order)

			if useMutex {
				mu.Lock()
			}
			stats.ProcessedCount++
			stats.TotalAmount += order.Amount

			if order.Amount > 5000 {
				stats.BigOrdersCount++
			}
			if useMutex {
				mu.Unlock()
			}
		}(Orders[i])
	}

	wg.Wait()

	fmt.Println("Всего заказов: ", ordersCount)
	fmt.Println("Обработано заказов: ", stats.ProcessedCount)
	fmt.Println("Общая сумма заказов: ", stats.TotalAmount)
	fmt.Println("Заказов больше 5000: ", stats.BigOrdersCount)

	fmt.Println("")
	fmt.Println("Нажмите Enter для завершения")
	fmt.Scanln()
}
