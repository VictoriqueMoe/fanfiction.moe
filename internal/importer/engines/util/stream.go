package util

import (
	"bufio"
	"bytes"
	"io"
)

const (
	scanChunk = 32 << 10
)

var (
	utf8BOM = []byte{0xEF, 0xBB, 0xBF}
)

func SkipBOM(r io.Reader) io.Reader {
	buffered := bufio.NewReader(r)

	head, _ := buffered.Peek(len(utf8BOM))
	if bytes.Equal(head, utf8BOM) {
		_, _ = buffered.Discard(len(utf8BOM))
	}

	return buffered
}

func ContainsAll(r io.Reader, needles ...[]byte) bool {
	overlap := 0
	for _, needle := range needles {
		overlap = max(overlap, len(needle)-1)
	}

	found := make([]bool, len(needles))
	remaining := len(needles)
	window := make([]byte, 0, scanChunk+overlap)
	chunk := make([]byte, scanChunk)

	for remaining > 0 {
		n, err := r.Read(chunk)
		window = append(window, chunk[:n]...)

		for i, needle := range needles {
			if !found[i] && bytes.Contains(window, needle) {
				found[i] = true
				remaining--
			}
		}

		if err != nil {
			break
		}

		if keep := min(overlap, len(window)); keep > 0 {
			window = append(window[:0], window[len(window)-keep:]...)
		} else {
			window = window[:0]
		}
	}

	return remaining == 0
}
