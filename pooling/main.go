package main

import (
	"fmt"
	"runtime"
)

func main() {

	ch := make(chan string)
	g := runtime.NumCPU()

	for w := range g {
		go func() {
			for str := range ch {
				fmt.Printf("worker %d received %s\n", w, str)
			}
		}()
	}

	work := 100

	for w := range work {
		ch <- fmt.Sprintf("paper %d", w)
	}

	close(ch)

	fmt.Println("All works done")
}
