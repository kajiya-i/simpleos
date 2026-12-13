package chip8

import (
	"errors"
	"testing"
)

// newTestMachine は命令列を 0x200 から並べた Machine を返す。
func newTestMachine(t *testing.T, program ...uint16) *Machine {
	t.Helper()
	rom := make([]byte, 0, len(program)*2)
	for _, op := range program {
		rom = append(rom, byte(op>>8), byte(op))
	}
	m := New()
	if err := m.LoadROM(rom); err != nil {
		t.Fatal(err)
	}
	return m
}

// step は n 命令実行し、エラーならテストを止める。
func step(t *testing.T, m *Machine, n int) {
	t.Helper()
	for range n {
		if err := m.Step(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOpcodeFields(t *testing.T) {
	op := opcode(0xD123)
	if op.kind() != 0xD || op.x() != 1 || op.y() != 2 || op.n() != 3 {
		t.Errorf("kind/x/y/n = %x/%x/%x/%x", op.kind(), op.x(), op.y(), op.n())
	}
	if op.nn() != 0x23 || op.nnn() != 0x123 {
		t.Errorf("nn/nnn = %#x/%#x", op.nn(), op.nnn())
	}
}

func TestFetchAdvancesPC(t *testing.T) {
	m := newTestMachine(t, 0xABCD)
	if op := m.fetch(); op != 0xABCD {
		t.Errorf("fetch = %#04x, want 0xABCD", uint16(op))
	}
	if m.PC != ProgramStart+2 {
		t.Errorf("PC = %#04x, want %#04x", m.PC, ProgramStart+2)
	}
}

func TestUnknownOpcode(t *testing.T) {
	m := newTestMachine(t, 0xFFFF)
	if err := m.Step(); !errors.Is(err, ErrUnknownOpcode) {
		t.Fatalf("err = %v, want ErrUnknownOpcode", err)
	}
}
