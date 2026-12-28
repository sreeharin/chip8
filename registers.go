package main

type Registers struct {
	I     uint16
	PC    uint16
	Stack [16]uint16
	V     [16]uint8
	SP    uint8
	Delay uint8
	Sound uint8
}

func NewRegister() *Registers {
	return &Registers{}
}
