package main

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"batchapp/batch"
)

func runB1(wait bool) {
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		if wait {
			wg.Add(1)
		}

		go func(n int) {
			if wait {
				defer wg.Done()
			}
			fmt.Println("hello", n)
		}(i)
	}

	if wait {
		wg.Wait()
	} else {
		fmt.Println("main does not wait; some messages may not appear")
	}
}

func runB2() {
	ch := make(chan int, 2)

	ch <- 10
	ch <- 20
	close(ch)

	for value := range ch {
		fmt.Print(value, " ")
	}

	value, ok := <-ch
	fmt.Println(value, ok)
}

func runB3() {
	// 1: буфер хранит отправленное значение
	buffered := make(chan string, 1)
	buffered <- "ping"
	fmt.Println("buffered:", <-buffered)

	// 2: другая горутина получает значение
	ch := make(chan string)
	done := make(chan struct{})

	go func() {
		fmt.Println("goroutine:", <-ch)
		close(done)
	}()

	ch <- "ping"
	<-done
}

func squares(nums []int) []int {
	results := make([]int, len(nums))
	var wg sync.WaitGroup

	for i, number := range nums {
		wg.Add(1)

		go func(i, number int) {
			defer wg.Done()
			results[i] = number * number
		}(i, number)
	}

	wg.Wait()
	return results
}

func runB4() {
	nums := []int{2, 3, 4, 5}
	fmt.Println("B4:", squares(nums))
}

func runI1() {
	jobs := make(chan int, 1)

	for i := 1; i <= 3; i++ {
		select {
		case jobs <- i:
			fmt.Println("queued", i)
		default:
			fmt.Println("full", i)
		}
	}
}

func firstOrTimeout(ch <-chan string, d time.Duration) (string, error) {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case value, ok := <-ch:
		if !ok {
			return "", errors.New("channel closed before a value")
		}
		return value, nil

	case <-timer.C:
		return "", errors.New("timeout")
	}
}

func runI2() {
	ready := make(chan string, 1)
	ready <- "hello"

	value, err := firstOrTimeout(ready, time.Second)
	fmt.Println("I2 received:", value, "error:", err)

	empty := make(chan string)
	value, err = firstOrTimeout(empty, 10*time.Millisecond)
	fmt.Println("I2 timeout:", value, "error:", err)
}

func makeTitles() []string {
	titles := make([]string, 100)

	for i := range titles {
		titles[i] = fmt.Sprintf("Book %d", i+1)
	}

	return titles
}

// спец небезопасный вариант для проверки с -race
func addTitlesUnsafe(input []string) []string {
	var titles []string
	var wg sync.WaitGroup

	for _, title := range input {
		wg.Add(1)

		go func(title string) {
			defer wg.Done()
			titles = append(titles, title) // здесь гонка
		}(title)
	}

	wg.Wait()
	return titles
}

func addTitlesSafe(input []string) []string {
	var titles []string
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, title := range input {
		wg.Add(1)

		go func(title string) {
			defer wg.Done()

			mu.Lock()
			titles = append(titles, title)
			mu.Unlock()
		}(title)
	}

	wg.Wait()
	return titles
}

func runI3() {
	titles := addTitlesSafe(makeTitles())
	fmt.Println("I3 safely stored:", len(titles))
}

func runI3Racy() {
	titles := addTitlesUnsafe(makeTitles())
	fmt.Println("I3 racy stored:", len(titles))
}

func countByYear(books []batch.Book, after, workers int) map[int]int {
	counts := make(map[int]int)

	if workers < 1 {
		return counts
	}

	jobs := make(chan batch.Book, len(books))
	results := make(chan int, len(books))

	for _, book := range books {
		jobs <- book
	}
	close(jobs)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for book := range jobs {
				if book.Year > after {
					results <- book.Year
				}
			}
		}()
	}

	wg.Wait()
	close(results)

	for year := range results {
		counts[year]++
	}

	return counts
}

func runI4() {
	books := batch.Generate(1000)
	counts := countByYear(books, 2000, 4)

	total := 0
	for _, count := range counts {
		total += count
	}

	fmt.Println("I4 total after 2000:", total)
	fmt.Println("I4 books from 2025:", counts[2025])
}