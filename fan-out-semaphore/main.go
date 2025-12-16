package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"time"
)

func main() {
	gs := runtime.NumCPU()
	workers := 100

	ch := make(chan string)
	sem := make(chan struct{}, gs)

	for range workers {
		go func() {
			sem <- struct{}{}
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			ch <- "work done"
			<-sem
		}()
	}

	for range workers {
		data := <-ch
		fmt.Println(data)
	}

	close(ch)
	close(sem)
}
