package practice

/*

The core difference between unbuffered and buffered channels lies in synchronization versus queuing.

To understand why the first snippet deadlocks while the second one works, we have to look at the "handshake" mechanism of each.

1. Unbuffered Channels: The "Synchronous Handshake"
Think of an unbuffered channel like a relay race baton pass. The runner (sender) cannot let go of the baton until the next runner (receiver) has their hand firmly on it.

   ->Behavior: A send operation (ch <-) blocks until a receiver is ready. Conversely, a receive operation (<-ch) blocks until a sender provides a value.

   ->The Deadlock: The main goroutine tries to send "hello". Because there is no other goroutine running to receive it at that exact same moment,
    the main goroutine pauses and waits forever. It never reaches the line below where it would have received the message.

Contd. in 2-buf-ch-basic.go

*/

import "fmt"

type UnBufferedChannelPanic struct {
}

func (u *UnBufferedChannelPanic) Execute() {
	// Create a channel
	ch := make(chan string)

	// Send value to channel (this will block main)
	ch <- "hello" // This line will cause deadlock!

	// Receive value from channel
	msg := <-ch
	fmt.Println(msg)

}
