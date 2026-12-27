.PHONY: build run

build:
	go build -o bin/chip8 .

run:
	./bin/chip8 roms/ibm.ch8
