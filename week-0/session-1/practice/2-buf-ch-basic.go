package practice

/*

2. Buffered Channels: The "Mailbox"
A buffered channel is more like a mailbox with limited slots. You can drop off mail (send data) even if the recipient isn't home, as long as the mailbox isn't full.

   -> Behavior: * Send: Only blocks if the buffer is full.

       Receive: Only blocks if the buffer is empty.

   -> The Success: In this snippet we have a buffered channel of capacity  2. When you send "first" and "second", the "mailbox" has room.
      The main goroutine doesn't have to wait for a receiver; it just drops the data in the buffer and moves to the next line of code. It only encounters a
	  problem (blocking) if it tries to send a third message before any are emptied.

*/

import "fmt"

type BufferedChannelBasic struct {
}

func (u *BufferedChannelBasic) Execute() {
	// Create a buffered channel with capacity of 2
	ch := make(chan string, 2)

	// Send two messages (won't block because buffer has space)
	ch <- "first"
	fmt.Println("Sent first message")
	ch <- "second"
	fmt.Println("Sent second message")

	// Try to send a third message (this would block!)
	// ch <- "third" // Uncomment to see blocking behavior

	// Receive messages
	fmt.Println(<-ch) // "first"
	fmt.Println(<-ch) // "second"

}
