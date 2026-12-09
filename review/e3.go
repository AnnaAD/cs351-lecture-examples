package main

import (
	"fmt"
)

var value int

func w(ch1 chan int, ch2 chan int) {
	ch1 <- 1
	value += 1
	ch2 <- 1
	<-ch1
}

func main() {
	value = 5

	ch1 := make(chan int,3)
	ch2 := make(chan int)
	for range 3 {
		go w(ch1, ch2)
	}

	<-ch2
	<-ch2
	<-ch2

	fmt.Println(value)
}
