package main

import (
	"os"

	Practice "github.com/go-concurrency/week-0/seesion-1/practice"
)

type Usecase interface {
	Execute()
}

var registry = map[string]Usecase{
	"1": &Practice.UnBufferedChannelPanic{},
	"2": &Practice.BufferedChannelBasic{},
	// "3": &WGExample{},
}

func main() {
	args := os.Args[1:]

	registry[args[0]].Execute()
}
