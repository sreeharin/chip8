package main

// I00E0 is used to clear the display
// 00E0 - CLS
func I00E0() {}

// I00EE is used to return from the subroutine
// 00EE - RET
func (r *Registers) I00EE() {
	r.PC = r.Stack[r.SP]
	r.SP--	
}

// I1nnn is used to jump to location nnn
// 1nnn - JP addr
func (r *Registers) I1nnn(inst uint8) {
	// mask := 0x0FF
	r.PC = inst & 0x0FFF
}

// I2nnn is used to call subroutine at nnn
// 2nnn - CALL addr
func (r *Registers) I2nnn(inst uint8) {
	r.SP++
	r.Stack[r.SP] = r.PC
	r.PC = inst & 0x0FFF
}

// I3xkk is used to skip next instruction if Vx = kk
// 3xkk - SE Vx, byte
func (r *Registers) I3xkk(inst uint8) {
	x := inst & 0x0F00
	kk := inst & 0x00FF

	if r.V[x] == kk {
		r.PC += 2
	}
}

// I4xkk - Skip next instruction if Vx != kk.
// 4xkk - SNE Vx, byte
func I4xkk() {}

// I5xy0 - Skip next instruction if Vx = Vy.
// 5xy0 - SE Vx, Vy
func I5xy0() {}

// I6xkk - Set Vx = kk.
// 6xkk - LD Vx, byte
func I6xkk() {}

// I7xkk - Set Vx = Vx + kk.
// 7xkk - ADD Vx, byte
func I7xkk() {}

// I8xy0 - Set Vx = Vy.
// 8xy0 - LD Vx, Vy
func I8xy0() {}

// I8xy1 - Set Vx = Vx OR Vy.
// 8xy1 - OR Vx, Vy
func I8xy1() {}

// I8xy2 - Set Vx = Vx AND Vy.
// 8xy2 - AND Vx, Vy
func I8xy2() {}

// I8xy3 - Set Vx = Vx XOR Vy.
// 8xy3 - XOR Vx, Vy
func I8xy3() {}

// I8xy4 - Set Vx = Vx + Vy, set VF = carry.
// 8xy4 - ADD Vx, Vy
func I8xy4() {}

// I8xy5 - Set Vx = Vx - Vy, set VF = NOT borrow.
// 8xy5 - SUB Vx, Vy
func I8xy5() {}

// I8xy6 - Set Vx = Vx SHR 1.
// 8xy6 - SHR Vx {, Vy}
func I8xy6() {}

// I8xy7 - Set Vx = Vy - Vx, set VF = NOT borrow.
// 8xy7 - SUBN Vx, Vy
func I8xy7() {}

// I8xyE - Set Vx = Vx SHL 1.
// 8xyE - SHL Vx {, Vy}
func I8xyE() {}

// I9xy0 - Skip next instruction if Vx != Vy.
// 9xy0 - SNE Vx, Vy
func I9xy0() {}

// IAnnn - Set I = nnn.
// Annn - LD I, addr
func IAnnn() {}

// IBnnn Jump to location nnn + V0.
// Bnnn - JP V0, addr
func IBnnn() {}

// ICxkk Set Vx = random byte AND kk.
// Cxkk - RND Vx, byte
func ICxkk() {}

// IDxyn Display n-byte sprite starting at memory location I at (Vx, Vy), set VF = collision.
// Dxyn - DRW Vx, Vy, nibble
func IDxyn() {}

// IEx9E Skip next instruction if key with the value of Vx is pressed.
// Ex9E - SKP Vx
func IEx9E() {}

// IExA1 Skip next instruction if key with the value of Vx is not pressed.
// ExA1 - SKNP Vx
func IExA1() {}

// IFx07 Set Vx = delay timer value.
// Fx07 - LD Vx, DT
func IFx07() {}

// IFx0A Wait for a key press, store the value of the key in Vx.
// Fx0A - LD Vx, K
func IFx0A() {}

// IFx15 Set delay timer = Vx.
// Fx15 - LD DT, Vx
func IFx15() {}

// IFx18 Set sound timer = Vx.
// Fx18 - LD ST, Vx
func IFx18() {}

// IFx1E Set I = I + Vx.
// Fx1E - ADD I, Vx
func IFx1E() {}

// IFx29 Set I = location of sprite for digit Vx.
// Fx29 - LD F, Vx
func IFx29() {}

// IFx33 Store BCD representation of Vx in memory locations I, I+1, and I+2.
// Fx33 - LD B, Vx
func IFx33() {}

// IFx55 Store registers V0 through Vx in memory starting at location I.
// Fx55 - LD [I], Vx
func IFx55() {}

// IFx65 Read registers V0 through Vx from memory starting at location I.
// Fx65 - LD Vx, [I]
func IFx65() {}
