package main

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Bad
func reverseConcat(s string) string {
	r := ""
	for _, c := range s {
		r = string(c) + r
	}
	return r
}

// Bad, but better
func reverseStandard(s string) string {
	/* Converts to a slice, reverses. */
	s_ := strings.Split(s, "")
	slices.Reverse(s_)
	return strings.Join(s_, "")
}

// Reverse on runes
func reverseRunes(s string) string {
	r := []rune(s)
	slices.Reverse(r)
	return string(r)
}

// Save allocation by using []byte
func reverseBytes(s string) string {
	b := make([]byte, len(s))
	i := len(b)
	for _, r := range s {
		i -= utf8.RuneLen(r)
		utf8.EncodeRune(b[i:], r)
	}
	return string(b)
}

func main() {
	s := "Hello, world"
	fmt.Println("Concat Version:\t", reverseConcat(s))
	fmt.Println("Stdlib Version:\t", reverseStandard(s))
	fmt.Println("Rune Version:\t", reverseRunes(s))
	fmt.Println("Bytes Version:\t", reverseBytes(s))
}
