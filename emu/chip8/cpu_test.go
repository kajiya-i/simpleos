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

func TestJump(t *testing.T) {
	m := newTestMachine(t, 0x1ABC)
	step(t, m, 1)
	if m.PC != 0xABC {
		t.Errorf("PC = %#04x, want 0xABC", m.PC)
	}
}

func TestCallAndReturn(t *testing.T) {
	// 0x200: CALL 0x206
	// 0x202: (戻り先)
	// 0x206: RET
	m := newTestMachine(t, 0x2206, 0x0000, 0x0000, 0x00EE)
	step(t, m, 1)
	if m.PC != 0x206 || m.SP != 1 || m.Stack[0] != 0x202 {
		t.Fatalf("after CALL: PC=%#04x SP=%d Stack[0]=%#04x", m.PC, m.SP, m.Stack[0])
	}
	step(t, m, 1)
	if m.PC != 0x202 || m.SP != 0 {
		t.Fatalf("after RET: PC=%#04x SP=%d", m.PC, m.SP)
	}
}

func TestStackErrors(t *testing.T) {
	m := newTestMachine(t, 0x00EE)
	if err := m.Step(); !errors.Is(err, ErrStackUnderflow) {
		t.Errorf("RET on empty stack: err = %v", err)
	}

	m = newTestMachine(t, 0x2200) // 自分自身を呼び続ける
	step(t, m, stackDepth)
	if err := m.Step(); !errors.Is(err, ErrStackOverflow) {
		t.Errorf("CALL on full stack: err = %v", err)
	}
}

func TestSkips(t *testing.T) {
	tests := []struct {
		name   string
		op     uint16
		v1, v2 byte
		skip   bool
	}{
		{"3XNN equal", 0x3142, 0x42, 0, true},
		{"3XNN not equal", 0x3142, 0x41, 0, false},
		{"4XNN not equal", 0x4142, 0x41, 0, true},
		{"4XNN equal", 0x4142, 0x42, 0, false},
		{"5XY0 equal", 0x5120, 7, 7, true},
		{"5XY0 not equal", 0x5120, 7, 8, false},
		{"9XY0 not equal", 0x9120, 7, 8, true},
		{"9XY0 equal", 0x9120, 7, 7, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestMachine(t, tt.op)
			m.V[1], m.V[2] = tt.v1, tt.v2
			step(t, m, 1)
			want := uint16(ProgramStart + 2)
			if tt.skip {
				want += 2
			}
			if m.PC != want {
				t.Errorf("PC = %#04x, want %#04x", m.PC, want)
			}
		})
	}
}

func TestLoadAndAdd(t *testing.T) {
	m := newTestMachine(t, 0x6AFF, 0x7A02) // VA = 0xFF; VA += 2
	step(t, m, 2)
	if m.V[0xA] != 0x01 {
		t.Errorf("VA = %#02x, want 0x01 (wraps)", m.V[0xA])
	}
	if m.V[0xF] != 0 {
		t.Errorf("7XNN must not touch VF, got %d", m.V[0xF])
	}
}

func TestALU(t *testing.T) {
	tests := []struct {
		name   string
		op     uint16
		vx, vy byte
		wantX  byte
		wantVF byte
	}{
		{"LD (VF untouched)", 0x8120, 0x00, 0x33, 0x33, 0xAA},
		{"OR", 0x8121, 0xF0, 0x0F, 0xFF, 0},
		{"AND", 0x8122, 0xF0, 0x3C, 0x30, 0},
		{"XOR", 0x8123, 0xFF, 0x0F, 0xF0, 0},
		{"ADD no carry", 0x8124, 0x10, 0x20, 0x30, 0},
		{"ADD carry", 0x8124, 0xFF, 0x02, 0x01, 1},
		{"SUB no borrow", 0x8125, 0x30, 0x10, 0x20, 1},
		{"SUB borrow", 0x8125, 0x10, 0x30, 0xE0, 0},
		{"SHR", 0x8126, 0x00, 0x03, 0x01, 1},
		{"SUBN no borrow", 0x8127, 0x10, 0x30, 0x20, 1},
		{"SUBN borrow", 0x8127, 0x30, 0x10, 0xE0, 0},
		{"SHL", 0x812E, 0x00, 0x81, 0x02, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestMachine(t, tt.op)
			m.V[1], m.V[2] = tt.vx, tt.vy
			m.V[0xF] = 0xAA // 前の値が残っていないことを確かめる
			step(t, m, 1)
			if m.V[1] != tt.wantX {
				t.Errorf("V1 = %#02x, want %#02x", m.V[1], tt.wantX)
			}
			if m.V[0xF] != tt.wantVF {
				t.Errorf("VF = %d, want %d", m.V[0xF], tt.wantVF)
			}
		})
	}
}

func TestALUFlagWinsOverResult(t *testing.T) {
	m := newTestMachine(t, 0x8F14) // VF += V1
	m.V[0xF], m.V[1] = 0xFF, 0x02
	step(t, m, 1)
	if m.V[0xF] != 1 {
		t.Errorf("VF = %#02x, want carry flag 1", m.V[0xF])
	}
}

func TestIndexJumpRandom(t *testing.T) {
	m := newTestMachine(t, 0xA123)
	step(t, m, 1)
	if m.I != 0x123 {
		t.Errorf("I = %#04x, want 0x123", m.I)
	}

	m = newTestMachine(t, 0xB300)
	m.V[0] = 0x10
	step(t, m, 1)
	if m.PC != 0x310 {
		t.Errorf("PC = %#04x, want 0x310", m.PC)
	}

	m = newTestMachine(t, 0xC30F)
	m.rand = func() byte { return 0xAB }
	step(t, m, 1)
	if m.V[3] != 0x0B {
		t.Errorf("V3 = %#02x, want 0x0B", m.V[3])
	}
}
