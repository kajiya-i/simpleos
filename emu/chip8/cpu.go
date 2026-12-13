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
	x, y := op.x(), op.y()
	switch op.kind() {
	case 0x0:
		switch op {
		case 0x00E0: // CLS
			m.Display = [len(m.Display)]bool{}
			return nil
		case 0x00EE: // RET
			return m.ret()
		}
		return ErrUnknownOpcode // 0NNN（機械語ルーチン呼び出し）は非対応
	case 0x1: // JP NNN
		m.PC = op.nnn()
	case 0x2: // CALL NNN
		return m.call(op.nnn())
	case 0x3: // SE Vx, NN
		m.skipIf(m.V[x] == op.nn())
	case 0x4: // SNE Vx, NN
		m.skipIf(m.V[x] == op.nn())
	case 0x5: // SE Vx, Vy
		if op.n() != 0 {
			return ErrUnknownOpcode
		}
		m.skipIf(m.V[x] == m.V[y])
	case 0x6: // LD Vx, NN
		m.V[x] = op.nn()
	case 0x7: // ADD Vx, NN（キャリーは立てない）
		m.V[x] += op.nn()
	case 0x8:
		return m.executeALU(op)
	case 0x9: // SNE Vx, Vy
		if op.n() != 0 {
			return ErrUnknownOpcode
		}
		m.skipIf(m.V[x] != m.V[y])
	case 0xA: // LD I, NNN
		m.I = op.nnn()
	case 0xB: // JP V0, NNN
		m.PC = op.nnn() + uint16(m.V[0])
	case 0xC: // RND Vx, NN
		m.V[x] = m.rand() & op.nn()
	case 0xD: // DRW Vx, Vy, N
		m.draw(m.V[x], m.V[y], op.n())
	case 0xE:
		switch op.nn() {
		case 0x9E: // SKP Vx
			m.skipIf(m.Keys[m.V[x]&0xF])
		case 0xA1: // SKNP Vx
			m.skipIf(!m.Keys[m.V[x]&0xF])
		default:
			return ErrUnknownOpcode
		}
	case 0xF:
		return m.executeMisc(op)
	default:
		return ErrUnknownOpcode
	}
	return nil
}

// executeALU は 8XYN 系。
// VF への書き込みは必ず最後に行う。x == 0xF のときに結果よりフラグを優先するため。
// 挙動はオリジナルの COSMAC VIP に合わせる（論理演算で VF を 0 に、シフトは Vy を使う）。
func (m *Machine) executeALU(op opcode) error {
	x, y := op.x(), op.y()
	vx, vy := m.V[x], m.V[y]
	switch op.n() {
	case 0x0: // LD Vx, Vy
		m.V[x] = vy
	case 0x1: // OR
		m.V[x] = vx | vy
		m.V[0xF] = 0
	case 0x2: // AND
		m.V[x] = vx & vy
		m.V[0xF] = 0
	case 0x3: // XOR
		m.V[x] = vx ^ vy
		m.V[0xF] = 0
	case 0x4: // ADD Vx, Vy（VF = キャリー）
		sum := uint16(vx) + uint16(vy)
		m.V[x] = byte(sum)
		m.V[0xF] = byte(sum >> 8)
	case 0x5: // SUB Vx, Vy（VF = ボローなし）
		m.V[x] = vx - vy
		m.V[0xF] = boolToByte(vx >= vy)
	case 0x6: // SHR（VF = 押し出されたビット）
		m.V[x] = vy >> 1
		m.V[0xF] = vy & 1
	case 0x7: // SUBN Vx, Vy（Vx = Vy - Vx）
		m.V[x] = vy - vx
		m.V[0xF] = boolToByte(vy>= vx)
	case 0xE: // SHL
		m.V[x] = vy << 1
		m.V[0xF] = vy >> 7
	default:
		return ErrUnknownOpcode
	}
	return nil
}

// executeMisc は FXNN 系。
func (m *Machine) executeMisc(op opcode) error {
	x := op.x()
	switch op.nn() {
	case 0x07: // LD Vx, DT
		m.V[x] = m.DelayTimer
	case 0x0A: // LD Vx, K (キーが押されるまで待つ)
		key, ok := m.pressedKey()
		if !ok {
			m.PC -= 2 // 同じ命令をもう一度実行させることで「待つ」
			return nil
		}
		m.V[x] = key
	case 0x15: // LD DT, Vx
		m.DelayTimer = m.V[x]
	case 0x18: // LD ST, Vx
		m.SoundTimer = m.V[x]
	case 0x1E: // ADD I, Vx
		m.I += uint16(m.V[x])
	case 0x29: // LD F, Vx (フォントの位置を I に)
		m.I = FontStart + uint16(m.V[x]&0xF)*fontGlyphSize
	case 0x33: // LD B, Vx (10 進 3 桁を I, I+1, I+2 に)
		v := m.V[x]
		m.Memory[addr(m.I)] = v / 100
		m.Memory[addr(m.I+1)] = v / 10 % 10
		m.Memory[addr(m.I+2)] = v % 10
	case 0x55: // LD [I], V0..Vx
		for i := range x + 1 {
			m.Memory[addr(m.I+uint16(i))] = m.V[i]
		}
		m.I += uint16(x) + 1 // オリジナルは I を進める
	case 0x65: // LD V0..Vx, [I]
		for i := range x + 1 {
			m.V[i] = m.Memory[addr(m.I+uint16(i))]
		}
		m.I += uint16(x) + 1
	default:
		return ErrUnknownOpcode
	}
	return nil
}

// pressedKey は押されているキーのうち最も小さい番号を返す。
// TODO: オリジナルは「押して離した」ときに確定する。フロントエンドを作るときに直す。
func (m *Machine) pressedKey() (byte, bool) {
	for k, down := range m.Keys {
		if down {
			return byte(k), true
		}
	}
	return 0, false
}

func (m *Machine) call(target uint16) error {
	if int(m.SP) >= len(m.Stack) {
		return ErrStackOverflow
	}
	m.Stack[m.SP] = m.PC // fetch 済みなので PC は次の命令を指す
	m.SP++
	m.PC = target
	return nil
}

func (m *Machine) ret() error {
	if m.SP == 0 {
		return ErrStackUnderflow
	}
	m.SP--
	m.PC = m.Stack[m.SP]
	return nil
}

func (m *Machine) skipIf(cond bool) {
	if cond {
		m.PC += 2
	}
}

func boolToByte(b bool) byte {
	if b {
		return 1
	}
	return 0
}
