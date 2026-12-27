package main

import "os"

type Memory struct {
	Ram [4096]byte
}

// Load loads the contents from the rom to memory
func (m *Memory) Load(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	startAddr := 0x200
	copy(m.Ram[startAddr-0x1:], data)

	return nil
}
