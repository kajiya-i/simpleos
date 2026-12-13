package chip8

import (
	"errors"
	"testing"
)

func TestNewInitialState(t *testing.T) {
	m := New()
	if m.PC != ProgramStart {
		t.Errorf("PC = %#04x, want %#04x", m.PC, ProgramStart)
	}
	// フォント "0" の先頭バイトが所定の位置にあること
	if got := m.Memory[FontStart]; got != 0xF0 {
		t.Errorf("Memory[FontStart] = %#02x, want 0xF0", got)
	}
	// フォント "F" の最終バイト
	if got := m.Memory[FontStart+len(fontset)-1]; got != 0x80 {
		t.Errorf("last font byte = %#02x, want 0x80", got)
	}
}

func TestLoadROM(t *testing.T) {
	m := New()
	if err := m.LoadROM([]byte{0x12, 0x34}); err != nil {
		t.Fatal(err)
	}
	if m.Memory[ProgramStart] != 0x12 || m.Memory[ProgramStart+1] != 0x34 {
		t.Errorf("rom not loaded at %#04x", ProgramStart)
	}
}

func TestLoadROMTooLarge(t *testing.T) {
	m := New()
	err := m.LoadROM(make([]byte, MemorySize-ProgramStart+1))
	if !errors.Is(err, ErrROMTooLarge) {
		t.Fatalf("err = %v, want ErrRomTooLarge", err)
	}
}
