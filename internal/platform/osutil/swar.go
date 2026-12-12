package osutil

import (
	"encoding/binary"
	"math/bits"
)

const (
	newlineBroadcast uint64 = 0x0A0A0A0A0A0A0A0A
	loBits           uint64 = 0x0101010101010101
	hiBits           uint64 = 0x8080808080808080
)

// CountNewlines counts '\n' bytes in data using 64-bit SWAR (SIMD Within A Register)
// parallel byte comparison — processes 8 bytes per loop iteration with zero allocations.
func CountNewlines(data []byte) int {
	n := len(data)
	count := 0
	i := 0
	for i+8 <= n {
		w := binary.LittleEndian.Uint64(data[i:])
		x := w ^ newlineBroadcast
		mask := (x - loBits) &^ x & hiBits
		count += bits.OnesCount64(mask)
		i += 8
	}
	for ; i < n; i++ {
		if data[i] == '\n' {
			count++
		}
	}
	return count
}

// IndexLines scans data using 64-bit SWAR and returns the byte offset of the start
// of every line. Line 0 always starts at offset 0.
func IndexLines(data []byte) []int64 {
	if len(data) == 0 {
		return []int64{0}
	}
	// Pre-size using a cheap estimate to avoid repeated slice growth.
	est := max(16, len(data)/64)
	offsets := make([]int64, 1, est)
	offsets[0] = 0

	n := len(data)
	i := 0
	for i+8 <= n {
		w := binary.LittleEndian.Uint64(data[i:])
		x := w ^ newlineBroadcast
		mask := (x - loBits) &^ x & hiBits
		for mask != 0 {
			tz := bits.TrailingZeros64(mask)
			pos := i + (tz >> 3) + 1
			if pos < n {
				offsets = append(offsets, int64(pos))
			}
			mask &= mask - 1
		}
		i += 8
	}
	for ; i < n; i++ {
		if data[i] == '\n' && i+1 < n {
			offsets = append(offsets, int64(i+1))
		}
	}
	return offsets
}

// LineSlice returns line idx (without trailing '\r' or '\n') using precomputed offsets.
func LineSlice(data []byte, offsets []int64, idx int) []byte {
	if idx < 0 || idx >= len(offsets) || len(data) == 0 {
		return nil
	}
	start := int(offsets[idx])
	end := len(data)
	if idx+1 < len(offsets) {
		end = int(offsets[idx+1])
	}
	if end > start && data[end-1] == '\n' {
		end--
	}
	if end > start && data[end-1] == '\r' {
		end--
	}
	return data[start:end]
}
