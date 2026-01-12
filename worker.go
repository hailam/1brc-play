package main

import (
	"runtime"
	"sync"
	"unsafe"
)

// Chunk represents a portion of the file to process
type Chunk struct {
	Start int
	End   int
}

// SplitIntoChunks divides the file data into N chunks aligned to newline boundaries
func SplitIntoChunks(data []byte, numChunks int) []Chunk {
	dataLen := len(data)
	if dataLen == 0 {
		return nil
	}

	chunkSize := dataLen / numChunks
	chunks := make([]Chunk, 0, numChunks)

	start := 0
	for i := 0; i < numChunks && start < dataLen; i++ {
		end := start + chunkSize

		if i == numChunks-1 || end >= dataLen {
			end = dataLen
		} else {
			// Find newline to align chunk boundary
			for end < dataLen && data[end] != '\n' {
				end++
			}
			if end < dataLen {
				end++
			}
		}

		if start < end {
			chunks = append(chunks, Chunk{Start: start, End: end})
		}
		start = end
	}

	return chunks
}

// ProcessChunkFast processes a chunk with optimized inlined operations
//
//go:nosplit
func ProcessChunkFast(data []byte, chunk Chunk) *HashMap {
	hm := NewHashMap()

	// Use base pointer + offset to avoid bounds check issues
	base := unsafe.Pointer(&data[0])
	ptr := unsafe.Add(base, chunk.Start)
	endOffset := uintptr(chunk.End)

	for uintptr(ptr)-uintptr(base) < endOffset {
		lineStart := ptr

		// Find semicolon - scan bytes directly (faster than SIMD for short strings)
		semiPtr := ptr
		for *(*byte)(semiPtr) != ';' {
			semiPtr = unsafe.Add(semiPtr, 1)
		}

		// Station name: from lineStart to semiPtr
		nameLen := int(uintptr(semiPtr) - uintptr(lineStart))
		name := unsafe.Slice((*byte)(lineStart), nameLen)

		// Move past semicolon
		ptr = unsafe.Add(semiPtr, 1)

		// Parse temperature inline
		// Formats: 9.1, 12.3, -4.5, -78.9
		b := (*byte)(ptr)
		neg := *b == '-'
		if neg {
			ptr = unsafe.Add(ptr, 1)
			b = (*byte)(ptr)
		}

		// First digit
		val := int32(*b - '0')
		ptr = unsafe.Add(ptr, 1)
		b = (*byte)(ptr)

		// Check if second char is dot or digit
		if *b != '.' {
			// Two digit integer: XX.X
			val = val*10 + int32(*b-'0')
			ptr = unsafe.Add(ptr, 1) // skip second digit
		}
		// Skip dot
		ptr = unsafe.Add(ptr, 1)
		b = (*byte)(ptr)

		// Decimal digit
		val = val*10 + int32(*b-'0')

		if neg {
			val = -val
		}

		// Skip decimal digit and newline
		ptr = unsafe.Add(ptr, 2)

		// Add to hashmap
		hm.AddMeasurement(name, val)
	}

	return hm
}

// ProcessParallel processes the entire file in parallel using multiple workers
func ProcessParallel(data []byte) *HashMap {
	numWorkers := runtime.NumCPU()
	chunks := SplitIntoChunks(data, numWorkers)

	if len(chunks) == 0 {
		return NewHashMap()
	}

	results := make([]*HashMap, len(chunks))
	var wg sync.WaitGroup
	wg.Add(len(chunks))

	for i, chunk := range chunks {
		go func(idx int, c Chunk) {
			defer wg.Done()
			results[idx] = ProcessChunkFast(data, c)
		}(i, chunk)
	}

	wg.Wait()

	// Merge all results
	final := results[0]
	for i := 1; i < len(results); i++ {
		final.Merge(results[i])
	}

	return final
}
