package lang

import (
	"unicode/utf16"
	"unicode/utf8"
)

// BytesOf turns a column in UTF-16 units into one in bytes.
func BytesOf(line string, units int) int {
	for i, r := range line {
		if units <= 0 {
			return i
		}
		units -= max(utf16.RuneLen(r), 1)
	}
	return len(line)
}

// UnitsOf is the opposite of BytesOf.
func UnitsOf(line string, bytes int) (units int) {
	for i := 0; i < bytes && i < len(line); {
		r, size := utf8.DecodeRuneInString(line[i:])
		units += max(utf16.RuneLen(r), 1)
		i += size
	}
	return units
}
