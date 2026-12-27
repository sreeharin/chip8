package main

import (
	// "fmt"
	"os"
)

type Memory struct {
	Ram [4096]byte
}

// Load loads the contents from the rom to memory
func (m *Memory) Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	copy(m.Ram[:], data)
	return nil
}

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
