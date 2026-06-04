package main

// Дополнение 2, несколько воркеров и канал.

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

const useMutex = true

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

func worker(id int, ordersChan <-chan Order, stats *Stats, mu *sync.Mutex, wg *sync.WaitGroup) {
	for curOrder := range ordersChan {
		defer wg.Done()

		wg.Add(1)

		processOrder(curOrder)

		if useMutex {
			mu.Lock()
		}
		stats.ProcessedCount++
		stats.TotalAmount += curOrder.Amount
		if curOrder.Amount > 5000 {
			stats.BigOrdersCount++
		}
		if useMutex {
			mu.Unlock()
		}
	}
}

func main() {
	const ordersCount = 1000
	const workerCount = 10

	Orders := generateOrders(ordersCount)

	var stats Stats
	var mu sync.Mutex
	var wg sync.WaitGroup

	ordersChan := make(chan Order)

	for i := 0; i < workerCount; i++ {
		go worker(i, ordersChan, &stats, &mu, &wg)
	}

	for i := 0; i < ordersCount; i++ {
		ordersChan <- Orders[i]
	}

	close(ordersChan)

	wg.Wait()

	fmt.Println("Всего заказов: ", ordersCount)
	fmt.Println("Обработано заказов: ", stats.ProcessedCount)
	fmt.Println("Общая сумма заказов: ", stats.TotalAmount)
	fmt.Println("Заказов больше 5000: ", stats.BigOrdersCount)

	fmt.Println("")
	fmt.Println("Нажмите Enter для завершения")
	fmt.Scanln()
}
