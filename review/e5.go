package main

import "fmt"

func w(ch1 chan int, ch2 chan int, out chan int) {
	for {
		fmt.Println("foo")
		select {
		case <-ch2:
			out <- 1
		case <-ch1:
			fmt.Println("bar")
		}
	}
}

func main() {

	ch1 := make(chan int)
	ch2 := make(chan int)
	out := make(chan int)

	go w(ch1, ch2, out)
	go w(ch1, ch2, out)

	ch1 <- 1

	done := false
	for !done {
		select {
		case <-out:
			done = true
			break
		default:
			ch1 <- 1
		}
	}

	fmt.Println("exit MAIN")
}
