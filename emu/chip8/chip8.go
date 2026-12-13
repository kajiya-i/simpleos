// Package chip8 は CHIP-8 仮想マシンを実装する。
package chip8

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

const (
	MemorySize    = 4096  // 4KiB のメモリ
	ProgramStart  = 0x200 // ROM の読み込み先（0x000-0x1FF はインタプリタ用の領域だった）
	FontStart     = 0x050 // 組み込みフォントの置き場所（慣習的な位置）
	DisplayWidth  = 64
	DisplayHeight = 32
	NumKeys       = 16
	stackDepth    = 16
	fontGlyphSize = 5     // 1 文字 = 8x5 ピクセル = 5 バイト
)

// ErrROMTooLarge は ROM がプログラム領域に収まらないときに返る。
var ErrROMTooLarge = errors.New("chip8: rom too large")

// fontset は 0-F の 16 文字。各行の上位 4 ビットだけを使う。
var fontset = [16 * fontGlyphSize]byte{
	0xF0, 0x90, 0x90, 0x90, 0xF0, // 0
	0x20, 0x60, 0x20, 0x20, 0x70, // 1
	0xF0, 0x10, 0xF0, 0x80, 0xF0, // 2
	0xF0, 0x10, 0xF0, 0x10, 0xF0, // 3
	0x90, 0x90, 0xF0, 0x10, 0x10, // 4
	0xF0, 0x80, 0xF0, 0x10, 0xF0, // 5
	0xF0, 0x80, 0xF0, 0x90, 0xF0, // 6
	0xF0, 0x10, 0x20, 0x40, 0x40, // 7
	0xF0, 0x90, 0xF0, 0x90, 0xF0, // 8
	0xF0, 0x90, 0xF0, 0x10, 0xF0, // 9
	0xF0, 0x90, 0xF0, 0x90, 0x90, // A
	0xE0, 0x90, 0xE0, 0x90, 0xE0, // B
	0xF0, 0x80, 0x80, 0x80, 0xF0, // C
	0xE0, 0x90, 0x90, 0x90, 0xE0, // D
	0xF0, 0x80, 0xF0, 0x80, 0xF0, // E
	0xF0, 0x80, 0xF0, 0x80, 0x80, // F
}

// Machine は CHIP-8 の全状態を持つ。
// フィールドを公開しているのは、フロントエンドとテストから直接見られるようにするため。
type Machine struct {
	Memory [MemorySize]byte
	V [16]byte       // V0-VF。VF はフラグ用レジスタを兼ねる
	I uint16         // インデックスレジスタ
	PC uint16        // プログラムカウンタ
	SP uint8         // スタックポインタ（次に積む位置）
	Stack [stackDepth]uint16

	DelayTimer byte  // 60Hz で 0 まで減る
	SoundTimer byte  // 0 より大きい間ブザーが鳴る

	Display [DisplayWidth * DisplayHeight]bool
	Keys [NumKeys]bool

	rand func() byte // テストで差し替えらえるように関数で持つ
}

// New は電源投入直後の Machine を返す。
func New() *Machine {
	m := &Machine{
		PC: ProgramStart,
		rand: func() byte { return byte(rand.UintN(256)) },
	}
	copy(m.Memory[FontStart:], fontset[:])
	return m
}

// LoadROM は ROM をプログラム領域にコピーする
func (m *Machine) LoadROM(rom []byte) error {
	if limit := MemorySize - ProgramStart; len(rom) > limit {
		return fmt.Errorf("%w: %d bytes (max %d)", ErrROMTooLarge, len(rom), limit)
	}
	copy(m.Memory[ProgramStart:], rom)
	return nil
}

// Pixel は (x, y) の画素が点灯しているかを返す。
func (m *Machine) Pixel(x, y int) bool {
	return m.Display[y*DisplayWidth+x]
}

// TickTimers は 60Hz で呼ぶ。Step とは別のクロックで動かすため分けている。
func (m *Machine) TickTimers() {
	if m.DelayTimer > 0 {
		m.DelayTimer--
	}
	if m.SoundTimer > 0 {
		m.SoundTimer--
	}
}

// Beeping はブザーを鳴らすべきかを返す。
func (m *Machine) Beeping() bool {
	return m.SoundTimer > 0
}
