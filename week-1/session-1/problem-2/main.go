package main

/*

Key Principles for Closing Channels to Avoid Deadlock:
1. Only the sender should close a channel. The receiver should never close it.
	Closing a channel from the receiver side can lead to a panic if the sender
	is still trying to send data, or cause the sender to block forever if it's
	waiting for a signal that never comes.
2. A channel should only be closed once. Attempting to close a channel multiple
	times will cause a runtime panic.
3. Receiving from a closed channel is safe. You can still read all remaining
	buffered data from a closed channel, after which further reads will yield
	the zero value of the channel's type and an ok of false.


When to Close the Channel:
1. Single Sender, Single Receiver: The single sender should close the channel
	immediately after sending all its data. The receiver should use a for-range
	loop to read all values until the channel is closed automatically.
2. Multiple Senders: A separate coordination mechanism, typically a
	sync.WaitGroup, is used to ensure all senders have finished their work.
	A dedicated goroutine then waits for the WaitGroup to complete and closes
	the channel.
*/

// Sender method via channel
func generator(ch chan<- int) {

	defer close(ch)
	for i := 1; i <= 5; i++ {
		ch <- i
	}

}

func main() {

	ch := make(chan int)
	// Closing channel here as well as from the Sender method(generator) would cause a panic
	// defer close(ch)
	go generator(ch)

	for i := 1; i <= 10; i++ {
		println(<-ch)
	}

	// for v := range ch {
	// 	println(v)
	// }
}
