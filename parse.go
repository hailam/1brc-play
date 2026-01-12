package main

// Temperature parsing is now inlined in worker.go for maximum performance.
// This file is kept for reference and potential fallback implementations.

// parseTemperatureFast parses temperature from bytes like "-12.3" or "5.7"
// Returns temperature * 10 as int32 (e.g., "-12.3" -> -123)
// Note: This is kept as reference; the actual parsing is inlined in ProcessChunkFast
//
//go:nosplit
func parseTemperatureFast(data []byte) int32 {
	var val int32
	var neg int32 = 1

	switch {
	case data[0] == '-' && data[2] == '.':
		neg = -1
		val = int32(data[1]-'0')*10 + int32(data[3]-'0')
	case data[0] == '-':
		neg = -1
		val = int32(data[1]-'0')*100 + int32(data[2]-'0')*10 + int32(data[4]-'0')
	case data[1] == '.':
		val = int32(data[0]-'0')*10 + int32(data[2]-'0')
	default:
		val = int32(data[0]-'0')*100 + int32(data[1]-'0')*10 + int32(data[3]-'0')
	}

	return val * neg
}
