package main

import (
	"unsafe"
)

// Custom open-addressing hash map optimized for 1BRC
// Optimizations:
// - Fast hash using first 8 bytes as uint64
// - Word-at-a-time comparison
// - Lazy initialization (no pre-fill loop)
// - Minimal branching

const (
	hashMapSize = 1 << 17 // 131072 slots for better distribution
	hashMapMask = hashMapSize - 1
)

// Station holds aggregated temperature data for a weather station
type Station struct {
	Name  []byte
	Sum   int64
	Count int64
	Min   int32
	Max   int32
}

// HashMap is a custom open-addressing hash map with linear probing
type HashMap struct {
	slots [hashMapSize]Station
}

// NewHashMap creates a new hash map (zero-initialized by Go)
func NewHashMap() *HashMap {
	return &HashMap{}
}

// fastHash computes a fast hash using the first 8 bytes
// Most station names are unique within first 8 bytes
//
//go:nosplit
func fastHash(data []byte) uint64 {
	n := len(data)
	if n >= 8 {
		return *(*uint64)(unsafe.Pointer(&data[0]))
	}
	// For short names, build hash manually
	var h uint64
	for i := 0; i < n; i++ {
		h |= uint64(data[i]) << (i * 8)
	}
	return h
}

// mixHash applies a quick mixing function for better distribution
//
//go:nosplit
func mixHash(h uint64) uint64 {
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	return h
}

// AddMeasurement adds a temperature measurement to the hash map
//
//go:nosplit
func (hm *HashMap) AddMeasurement(name []byte, temp int32) {
	h := mixHash(fastHash(name))
	idx := h & hashMapMask

	for {
		slot := &hm.slots[idx]

		// Empty slot (nil Name means empty)
		if slot.Name == nil {
			slot.Name = name
			slot.Min = temp
			slot.Max = temp
			slot.Sum = int64(temp)
			slot.Count = 1
			return
		}

		// Check if same station using fast comparison
		if fastBytesEqual(slot.Name, name) {
			// Update stats
			slot.Sum += int64(temp)
			slot.Count++
			if temp < slot.Min {
				slot.Min = temp
			}
			if temp > slot.Max {
				slot.Max = temp
			}
			return
		}

		// Collision - linear probe
		idx = (idx + 1) & hashMapMask
	}
}

// fastBytesEqual compares byte slices using word-at-a-time comparison
//
//go:nosplit
func fastBytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	n := len(a)

	// Compare 8 bytes at a time
	for n >= 8 {
		if *(*uint64)(unsafe.Pointer(&a[0])) != *(*uint64)(unsafe.Pointer(&b[0])) {
			return false
		}
		a = a[8:]
		b = b[8:]
		n -= 8
	}

	// Compare remaining bytes
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Iterate calls fn for each non-empty station in the map
func (hm *HashMap) Iterate(fn func(*Station)) {
	for i := range hm.slots {
		if hm.slots[i].Name != nil {
			fn(&hm.slots[i])
		}
	}
}

// Merge combines another hash map into this one
func (hm *HashMap) Merge(other *HashMap) {
	for i := range other.slots {
		slot := &other.slots[i]
		if slot.Name == nil {
			continue
		}

		h := mixHash(fastHash(slot.Name))
		idx := h & hashMapMask

		for {
			target := &hm.slots[idx]

			if target.Name == nil {
				// Copy station
				*target = *slot
				break
			}

			if fastBytesEqual(target.Name, slot.Name) {
				// Merge stats
				target.Sum += slot.Sum
				target.Count += slot.Count
				if slot.Min < target.Min {
					target.Min = slot.Min
				}
				if slot.Max > target.Max {
					target.Max = slot.Max
				}
				break
			}

			idx = (idx + 1) & hashMapMask
		}
	}
}
