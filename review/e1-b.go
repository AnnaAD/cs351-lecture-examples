package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex
	ch := make(chan int, 5)
	for i := range 3 {
		go func(i int) {
			mu.Lock()
			fmt.Println(i)
			ch <- i
			mu.Unlock()
		}(i)
	}
	mu.Lock()
	<-ch
	mu.Unlock()
}
