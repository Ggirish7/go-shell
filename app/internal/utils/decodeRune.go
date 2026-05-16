package utils

import (
	"io"
	"unicode/utf8"
)

func DecodeRune(first byte, r io.Reader) (rune, int) {
	if first < 0x80 {
		return rune(first), 1
	}

	var n int
	switch {
	case first&0xE0 == 0xC0:
		n = 2
	case first&0xF0 == 0xE0:
		n = 3
	case first&0xF8 == 0xF0:
		n = 4
	default:
		return utf8.RuneError, 1
	}

	buf := make([]byte, n)
	buf[0] = first
	if _, err := io.ReadFull(r, buf[1:]); err != nil {
		return utf8.RuneError, 1
	}

	rn, _ := utf8.DecodeRune(buf)
	return rn, n
}
