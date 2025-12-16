package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	works := 1000

	ch := make(chan string, works)

	for i := range works {
		go func() {
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			ch <- fmt.Sprintf("work %d done", i)
		}()
	}

	vals := make([]string, 0, works)
	for range works {
		val := <-ch
		vals = append(vals, val)
	}

	// doesn't necessarily to close channel here. since goroutines are not kept waiting(using channel with range operator).

	fmt.Println("All works done:", len(vals))
}
