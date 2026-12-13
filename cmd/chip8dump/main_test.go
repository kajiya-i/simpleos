package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// countROM は 0〜7 の数字を横に並べて描き、最後に無限ループで止まる。
var countROM = []byte{
	0x00, 0xE0, // 200: CLS
	0x60, 0x00, // 202: V0 = 0   (描く数字)
	0x61, 0x00, // 204: V1 = 0   (x)
	0x62, 0x00, // 206: V2 = 0   (y)
	0xF0, 0x29, // 208: I = font(V0)
	0xD1, 0x25, // 20A: DRW V1, V2, 5
	0x70, 0x01, // 20C: V0 += 1
	0x71, 0x06, // 20E: V1 += 6
	0x30, 0x08, // 210: if V0 == 8 skip
	0x12, 0x08, // 212: JP 208
	0x12, 0x14, // 214: JP 214 (停止)
}

func TestRunRendersDigits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "count.ch8")
	if err := os.WriteFile(path, countROM, 0o644); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := run(path, 100, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(out.String(), "\n")
	// 1 行目は枠。2 行目は "0" の上 2 行 (####, #..#) を重ねた "█▀▀█" になる
	if !strings.HasPrefix(lines[1], "|█▀▀█") {
		t.Errorf("unexpected first row: %q", lines[1])
	}
	t.Log("\n" + out.String())
}
