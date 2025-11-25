package main

import (
	"fmt"
	"sync"
	"time"
)

/*

The sync.WaitGroup in Go is a synchronization primitive used to wait for a collection of goroutines to finish their execution.

A WaitGroup uses a counter and provides three main methods: Add(), Done(), and Wait().
1. Add(delta int): This method increments the internal counter by the specified delta.
	You typically call this before starting a new goroutine to signal that the WaitGroup should expect another task to complete.
	A common pattern is to call wg.Add(1) for each new goroutine.
2. Done(): This method decrements the counter by one. It is called by a goroutine when it finishes its task.
	It is equivalent to calling wg.Add(-1). It is idiomatic to use defer wg.Done() immediately inside the goroutine function to
	ensure the counter is decremented even if the function panics or returns early.
3. Wait(): This method blocks the execution of the calling goroutine (usually the main goroutine) until the internal
	counter reaches zero. Once the counter is zero, the Wait() call returns, and the program can continue.
*/

func Worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("worker %d starts \n", id)
	dur := time.Duration(id * 200)
	time.Sleep(dur * time.Millisecond)
	fmt.Printf("go routine %d ends \n", id)
}

func main() {

	st := time.Now()
	fmt.Println("Main function starts")

	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go Worker(i, &wg)
	}

	wg.Wait()
	et := time.Since(st)
	fmt.Printf("Main function ends- %.2f", et.Seconds())

}
