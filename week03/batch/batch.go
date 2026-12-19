package batch

import (
	"context"
	"fmt"
	"sync"
)

type Book struct {
	ID    int
	Title string
	Year  int
}

func Generate(n int) []Book {
	books := make([]Book, n)

	for i := 0; i < n; i++ {
		books[i] = Book{
			ID:    i + 1,
			Title: fmt.Sprintf("Book %d", i+1),
			Year:  1950 + i%76,
		}
	}

	return books
}

func CountSequential(books []Book, after int) int {
	count := 0

	for _, book := range books {
		if book.Year > after {
			count++
		}
	}

	return count
}

func CountChannels(ctx context.Context, books []Book, after, workers int) (int, error) {
	if workers < 1 {
		return 0, fmt.Errorf("workers must be at least 1")
	}

	jobs := make(chan Book)
	results := make(chan int)

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return

				case book, ok := <-jobs:
					if !ok {
						return
					}

					if book.Year > after {
						select {
						case results <- 1:
						case <-ctx.Done():
							return
						}
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		defer close(jobs)

		for _, book := range books {
			select {
			case jobs <- book:
			case <-ctx.Done():
				return
			}
		}
	}()

	total := 0
	for result := range results {
		total += result
	}

	return total, ctx.Err()
}

func CountMutex(books []Book, after, workers int) int {
	if workers < 1 {
		return 0
	}

	var mu sync.Mutex
	var total int
	var wg sync.WaitGroup

	size := (len(books) + workers - 1) / workers

	for start := 0; start < len(books); start += size {
		end := start + size
		if end > len(books) {
			end = len(books)
		}

		wg.Add(1)

		go func(part []Book) {
			defer wg.Done()

			for _, book := range part {
				if book.Year > after {
					mu.Lock()
					total++
					mu.Unlock()
				}
			}
		}(books[start:end])
	}

	wg.Wait()
	return total
}