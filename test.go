// You can edit this code!
// Click here and start typing.
package main

import (
	"fmt"
	"sync"
)

var b chan int
var a chan int

func A() {
	val1 := <-a
	val2 := <-b
	b <- 2
	a <- 2
	fmt.Printf("%d-", val1+val2)
}

func B() {
	val1 := <-b
	val2 := <-a
	a <- 1
	b <- 1
	fmt.Printf("%d-", val1+val2)
}

func main() {

	for {
		a = make(chan int, 1)
		b = make(chan int, 1)

		var wg sync.WaitGroup

		wg.Add(1)
		wg.Add(1)
		go func() {
			A()
			wg.Done()
		}()
		go func() {
			B()
			wg.Done()
		}()
		a <- 2
		b <- 2
		wg.Wait()
		fmt.Println("itter")
	}

}
