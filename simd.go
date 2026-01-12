//go:build arm64

package main

// findByte16 scans up to 64 bytes for a delimiter using NEON SIMD
// Returns offset of first match, or -1 if not found
//
//go:noescape
func findByte16(data *byte, delim byte) int
