package byteutil

import "unicode/utf8"

func RuneToBytes(r rune) []byte {
	// 1. Defining a fixed-size array forces stack allocation
	var buf [utf8.UTFMax]byte

	// 2. Encode into the array by slicing it [:]
	n := utf8.EncodeRune(buf[:], r)

	// 3. Return a copy of the slice
	return buf[:n]
}
