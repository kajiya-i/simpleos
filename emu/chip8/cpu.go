package chip8

import (
	"errors"
	"fmt"
)

var (
	ErrUnknownOpcode = errors.New("chip8: unknown opcode")
	ErrStackOverflow = errors.New("chip8: stack overflow")
	ErrStackUnderflow = errors.New("chip8: stack underflow")
)

// opcode は 2 バイトの命令。ニブル単位でフィールドを取り出す。
//
//	0x D X Y N
//	     └─NN─┘
//	   └──NNN──┘
type opcode uint16

func (op opcode) kind() byte   { return byte(op >> 12)      }
func (op opcode) x()    int    { return int(op>>8) & 0xF    }
func (op opcode) y()    int    { return int(op>>4) & 0xF    }
func (op opcode) n()    byte   { return byte(op) & 0xF      }
func (op opcode) nn()   byte   { return byte(op)            }
func (op opcode) nnn()  uint16 { return uint16(op) & 0x0FFF }

// addr はメモリ外アクセスを防ぐため 12 ビットに丸める。
func addr(a uint16) uint16 { return a & (MemorySize - 1) }

// Step は 1 命令を実行する。
func (m *Machine) Step() error {
	pc := m.PC
	op := m.fetch()
	if err := m.execute(op); err != nil {
		return fmt.Errorf("pc=%#04x op=%#04x: %w", pc, uint16(op), err)
	}
	return nil
}

// fetch はビッグエンディアンで 2 バイト読み、PC を進める。
func (m *Machine) fetch() opcode {
	hi := m.Memory[addr(m.PC)]
	lo := m.Memory[addr(m.PC+1)]
	m.PC += 2
	return opcode(uint16(hi)<<8 | uint16(lo))
}

func (m *Machine) execute(op opcode) error {
	switch op.kind() {
	default:
		return ErrUnknownOpcode
	}
}
