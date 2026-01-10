# Points to Remember

## Channels

1. Channels are blocking by nature.
2. Send to channel operation `ch <- val` blocks until some other goroutine receives from the channel.
3. Receive from channel ` <- ch` blocks until some other goroutine sends to the channel