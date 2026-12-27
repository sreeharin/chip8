package main

import "os"

func main() {
	if len(os.Args) < 2 {
		panic("Expected rom file path")
	}

	path := os.Args[1]

	memory := &Memory{}
	if err := memory.Load(path); err != nil {
		panic(err)
	}
}
