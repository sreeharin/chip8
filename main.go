package main

import (
	"fmt"
	"os"
)

func main() {
	data, err := os.ReadFile("roms/ibm.ch8")
	if err != nil {
		panic(err)
	}

	fmt.Println(data)
}
