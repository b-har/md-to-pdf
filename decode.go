package main

import (
	"bytes"
	"encoding/binary"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// decodeText returns the file's text as UTF-8. It reads UTF-8 with or without
// a byte order mark, UTF-16 in either byte order, and otherwise Windows-1252,
// which is what Windows editors call ANSI in Western locales.
func decodeText(b []byte) []byte {
	switch {
	case bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}):
		return b[3:]
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}):
		return decodeUTF16(b[2:], binary.LittleEndian)
	case bytes.HasPrefix(b, []byte{0xFE, 0xFF}):
		return decodeUTF16(b[2:], binary.BigEndian)
	}
	if utf8.Valid(b) {
		return b
	}
	if order, ok := guessUTF16(b); ok {
		return decodeUTF16(b, order)
	}
	return decodeWindows1252(b)
}

func decodeUTF16(b []byte, order binary.ByteOrder) []byte {
	units := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		units = append(units, order.Uint16(b[i:]))
	}
	return []byte(string(utf16.Decode(units)))
}

// guessUTF16 recognizes UTF-16 without a byte order mark. Text that is mostly
// ASCII has a zero in every other byte, on the side that says which order.
func guessUTF16(b []byte) (binary.ByteOrder, bool) {
	n := len(b)
	if n < 4 || n%2 != 0 {
		return nil, false
	}
	if n > 4096 {
		n = 4096
	}
	var even, odd int
	for i := 0; i < n; i++ {
		if b[i] == 0 {
			if i%2 == 0 {
				even++
			} else {
				odd++
			}
		}
	}
	half := n / 2
	switch {
	case odd*10 > half*6 && even*10 <= half:
		return binary.LittleEndian, true
	case even*10 > half*6 && odd*10 <= half:
		return binary.BigEndian, true
	}
	return nil, false
}

// The characters Windows-1252 has at 0x80 to 0x9F. The rest of it is the
// same as Latin-1, where a byte is its own code point. Five bytes have no
// character and come out as the replacement character.
var windows1252High = [32]rune{
	0x20AC, 0xFFFD, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0xFFFD, 0x017D, 0xFFFD,
	0xFFFD, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0xFFFD, 0x017E, 0x0178,
}

func decodeWindows1252(b []byte) []byte {
	var sb strings.Builder
	sb.Grow(len(b) + len(b)/8)
	for _, c := range b {
		switch {
		case c < 0x80:
			sb.WriteByte(c)
		case c < 0xA0:
			sb.WriteRune(windows1252High[c-0x80])
		default:
			sb.WriteRune(rune(c))
		}
	}
	return []byte(sb.String())
}
