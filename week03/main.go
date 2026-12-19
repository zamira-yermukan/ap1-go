package main

import (
	"context"
	"flag"
	"fmt"
	"runtime"
	"sync"
	"time"

	"batchapp/batch"
)

// countRacy специалбно обновляет общий счётчик без мьютекса
func countRacy(books []batch.Book, after, workers int) int {
	if workers < 1 {
		return 0
	}

	total := 0
	var wg sync.WaitGroup
	size := (len(books) + workers - 1) / workers

	for start := 0; start < len(books); start += size {
		end := start + size
		if end > len(books) {
			end = len(books)
		}

		wg.Add(1)

		go func(part []batch.Book) {
			defer wg.Done()

			for _, book := range part {
				if book.Year > after {
					total++ // спец ошибка для демонстрации race detector
				}
			}
		}(books[start:end])
	}

	wg.Wait()
	return total
}

func main() {
	mode := flag.String("mode", "all", "all, racy, cancel, b1-no-wait, b1-wait")
	flag.Parse()

	books := batch.Generate(1000)
	const after = 2000

	switch *mode {
	case "racy":
		fmt.Println("racy:", countRacy(books, after, 4))

	case "cancel":
		before := runtime.NumGoroutine()

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		n, err := batch.CountChannels(ctx, books, after, 4)

		time.Sleep(10 * time.Millisecond)
		fmt.Println("counted before stop:", n < batch.CountSequential(books, after))
		fmt.Println("error:", err)
		fmt.Println("all workers exited:", runtime.NumGoroutine() == before)
		case "b1-no-wait":
	runB1(false)

case "b1-wait":
	runB1(true)

case "b2":
	runB2()

case "b3":
	runB3()

case "b4":
	runB4()

case "i1":
	runI1()

case "i2":
	runI2()

case "i3":
	runI3()

case "i3-racy":
	runI3Racy()

case "i4":
	runI4()
	
	default:
		sequential := batch.CountSequential(books, after)

		channels, err := batch.CountChannels(
			context.Background(),
			books,
			after,
			4,
		)

		mutex := batch.CountMutex(books, after, 4)

		fmt.Println("sequential:", sequential)
		fmt.Println("channels:", channels, err)
		fmt.Println("mutex:", mutex)
		fmt.Println("all equal:", sequential == channels && channels == mutex)
	}
}