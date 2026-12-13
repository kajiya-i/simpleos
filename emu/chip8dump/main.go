// chip8dump は ROM を指定サイクル実行し、最後の画面をターミナルに出す。
// 入力も音もないが、コアの動作確認には十分。
//
//	go run ./cmd/chip8dump -cycles 200 ibm.ch8
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/kajiya-i/simpleos/emu/chip8"
)

// 一般的に 1 秒あたり 500-700 命令。タイマーは 60Hz なので、おおよそ 10 命令ごとに 1 tick。
const cyclesPerTick = 10

func main() {
	cycles := flag.Int("cycles", 1000, "実行する命令数")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: %s [flags] rom.ch8\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	if err := run(flag.Arg(0), *cycles, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "chip8dump:", err)
		os.Exit(1)
	}
}

func run(path string, cycles int, w io.Writer) error {
	rom, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	m := chip8.New()
	if err := m.LoadROM(rom); err != nil {
		return err
	}
	for i := range cycles {
		if err := m.Step(); err != nil {
			return err
		}
		if i%cyclesPerTick == 0 {
			m.TickTimers()
		}
	}
	_, err = io.WriteString(w, render(m))
	return err
}

// render は上下 2 画素を 1 文字 (半角ブロック) にまとめて 64x16 文字で描く。
func render(m *chip8.Machine) string {
	var b strings.Builder
	border := "+" + strings.Repeat("-", chip8.DisplayWidth) + "+\n"
	b.WriteString(border)
	for y := 0; y < chip8.DisplayHeight; y += 2 {
		b.WriteByte('|')
		for x := range chip8.DisplayWidth {
			top, bottom := m.Pixel(x, y), m.Pixel(x, y+1)
			switch {
			case top && bottom:
				b.WriteString("█")
			case top:
				b.WriteString("▀")
			case bottom:
				b.WriteString("▄")
			default:
				b.WriteByte(' ')
			}
		}
		b.WriteString("|\n")
	}
	b.WriteString(border)
	return b.String()
}
