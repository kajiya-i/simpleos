package chip8

import (
	"strings"
	"testing"
)

// render は左上 w x h の範囲を '#' と '.' で文字列にする。
func render(m *Machine, w, h int) string {
	var b strings.Builder
	for y := range h {
		for x := range w {
			if m.Pixel(x, y) {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestDrawFontGlyph(t *testing.T) {
	// I = フォント "0" の位置, V0 = V1 = 0, DRW V0, V1, 5
	m := newTestMachine(t, 0xA000|FontStart, 0xD015)
	step(t, m, 2)

	want := "" +
		"####..\n" +
		"#..#..\n" +
		"#..#..\n" +
		"#..#..\n" +
		"####..\n" +
		"......\n"
	if got := render(m, 6, 6); got != want {
		t.Errorf("display:\n%s\nwant:\n%s", got, want)
	}
	if m.V[0xF] != 0 {
		t.Errorf("VF = %d, want 0 (no collision)", m.V[0xF])
	}
}

func TestDrawTwiceErasesAndSetsCollision(t *testing.T) {
	m := newTestMachine(t, 0xA000|FontStart, 0xD015, 0xD015)
	step(t, m, 3)
	if m.Display != ([len(m.Display)]bool{}) {
		t.Error("drawing the same sprite twice should erase it")
	}
	if m.V[0xF] != 1 {
		t.Errorf("VF = %d, want 1 (collision)", m.V[0xF])
	}
}

func TestDrawClipsAtRightEdge(t *testing.T) {
	m := newTestMachine(t, 0xA300, 0xD011)
	m.Memory[0x300] = 0xFF // 横一列 8 ドット
	m.V[0], m.V[1] = DisplayWidth-4, 0
	step(t, m, 2)
	for x := range DisplayWidth {
		want := x >= DisplayWidth-4
		if m.Pixel(x, 0) != want {
			t.Errorf("pixel(%d,0) = %v, want %v", x, m.Pixel(x, 0), want)
		}
	}
}

func TestDrawWrapsStartCoordinate(t *testing.T) {
	m := newTestMachine(t, 0xA300, 0xD011)
	m.Memory[0x300] = 0x80
	m.V[0], m.V[1] = DisplayWidth+2, DisplayHeight+3 // (66, 35) -> (2, 3)
	step(t, m, 2)
	if !m.Pixel(2, 3) {
		t.Error("start coordinate should wrap to (2, 3)")
	}
}

func TestClearScreen(t *testing.T) {
	m := newTestMachine(t, 0x00E0)
	m.Display[0] = true
	m.Display[len(m.Display)-1] = true
	step(t, m, 1)
	if m.Display != ([len(m.Display)]bool{}) {
		t.Error("CLS should clear the display")
	}
}
