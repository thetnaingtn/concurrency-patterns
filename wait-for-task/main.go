package main

import "fmt"

func main() {
	ch := make(chan string)

	go func() {
		val := <-ch
		fmt.Println("Received:", val)
	}()

	ch <- "task 1"
	fmt.Println("Sent task 1")
}
