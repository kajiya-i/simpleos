package chip8

import "testing"

func TestKeySkips(t *testing.T) {
	m := newTestMachine(t, 0xE19E, 0x0000, 0xE1A1)
	m.V[1] = 0x5
	m.Keys[0x5] = true

	step(t, m, 1) // SKP: 押されているのでスキップ
	if m.PC != 0x204 {
		t.Fatalf("SKP: PC = %#04x, want 0x204", m.PC)
	}
	step(t, m, 1) // SKNP: 押されているのでスキップしない
	if m.PC != 0x206 {
		t.Fatalf("SKNP: PC = %#04x, want 0x206", m.PC)
	}
}

func TestWaitForKey(t *testing.T) {
	m := newTestMachine(t, 0xF30A)
	step(t, m, 3)
	if m.PC != ProgramStart {
		t.Fatalf("should keep waiting, PC = %#04x", m.PC)
	}
	m.Keys[0xC] = true
	step(t, m, 1)
	if m.PC != ProgramStart+2 || m.V[3] != 0xC {
		t.Fatalf("PC = %#04x V3 = %#x, want 0x202 / 0xC", m.PC, m.V[3])
	}
}

func TestTimers(t *testing.T) {
	m := newTestMachine(t, 0xF015, 0xF118, 0xF207)
	m.V[0], m.V[1] = 2, 1
	step(t, m, 2)
	if !m.Beeping() {
		t.Error("should beep while sound timer > 0")
	}
	m.TickTimers()
	if m.Beeping() {
		t.Error("should stop beeping when sound timer reaches 0")
	}
	step(t, m, 1) // V2 = DT
	if m.V[2] != 1 {
		t.Errorf("V2 = %d, want 1", m.V[2])
	}
	m.TickTimers()
	m.TickTimers() // 0 より下には行かない
	if m.DelayTimer != 0 {
		t.Errorf("DelayTimer = %d, want 0", m.DelayTimer)
	}
}

func TestAddIndexAndFont(t *testing.T) {
	m := newTestMachine(t, 0xA100, 0xF01E, 0xF129)
	m.V[0], m.V[1] = 0x20, 0xA
	step(t, m, 2)
	if m.I != 0x120 {
		t.Errorf("I = %#04x, want 0x120", m.I)
	}
	step(t, m, 1)
	if want := uint16(FontStart + 0xA*fontGlyphSize); m.I != want {
		t.Errorf("I = %#04x, want %#04x (glyph A)", m.I, want)
	}
}

func TestBCD(t *testing.T) {
	m := newTestMachine(t, 0xA300, 0xF033)
	m.V[0] = 254
	step(t, m, 2)
	got := m.Memory[0x300:0x303]
	if got[0] != 2 || got[1] != 5 || got[2] != 4 {
		t.Errorf("BCD = %v, want [2 5 4]", got)
	}
}

func TestStoreAndLoadRegisters(t *testing.T) {
	m := newTestMachine(t, 0xA300, 0xF255, 0xA300, 0xF265)
	m.V[0], m.V[1], m.V[2], m.V[3] = 1, 2, 3, 99
	step(t, m, 2)
	if got := m.Memory[0x300:0x304]; got[0] != 1 || got[1] != 2 || got[2] != 3 || got[3] != 0 {
		t.Errorf("memory = %v, want [1 2 3 0] (V3 not stored)", got)
	}
	if m.I != 0x303 {
		t.Errorf("I = %#04x, want 0x303", m.I)
	}

	m.V = [16]byte{}
	step(t, m, 2)
	if m.V[0] != 1 || m.V[1] != 2 || m.V[2] != 3 || m.V[3] != 0 {
		t.Errorf("V0..V3 = %v", m.V[:4])
	}
}
