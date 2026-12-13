package chip8

// draw はメモリ[I] から始まる高さ height のスプライトを (x, y) に XOR で描く。
// 点灯していた画素を消した (衝突した) ら VF = 1。
//
// 開始座標は画面サイズで折り返すが、はみ出した部分は描かない (COSMAC VIP の挙動)。
// x, y はレジスタの値を受け取るので、VF を 0 にする前に読み終えている。
func (m *Machine) draw(x, y, height byte) {
	ox := int(x) % DisplayWidth
	oy := int(y) % DisplayHeight
	m.V[0xF] = 0

	for row := range int(height) {
		py := oy + row
		if py >= DisplayHeight {
			break
		}
		sprite := m.Memory[addr(m.I+uint16(row))]
		for col := range 8 {
			px := ox + col
			if px >= DisplayWidth {
				break
			}
			if sprite&(0x80>>col) == 0 {
				continue
			}
			i := py*DisplayWidth + px
			if m.Display[i] {
				m.V[0xF] = 1
			}
			m.Display[i] = !m.Display[i]
		}
	}
}
