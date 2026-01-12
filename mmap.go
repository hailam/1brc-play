package main

import (
	"os"
	"syscall"
)

// MappedFile represents a memory-mapped file
type MappedFile struct {
	Data []byte
	size int
}

// MapFile opens and memory-maps a file for reading
// Returns a MappedFile with the entire file contents as a byte slice
func MapFile(path string) (*MappedFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}

	size := int(fi.Size())
	if size == 0 {
		return &MappedFile{Data: nil, size: 0}, nil
	}

	// Memory-map the file
	data, err := syscall.Mmap(
		int(f.Fd()),
		0,
		size,
		syscall.PROT_READ,
		syscall.MAP_SHARED,
	)
	if err != nil {
		return nil, err
	}

	return &MappedFile{
		Data: data,
		size: size,
	}, nil
}

// Close unmaps the file from memory
func (mf *MappedFile) Close() error {
	if mf.Data == nil {
		return nil
	}
	return syscall.Munmap(mf.Data)
}

// Size returns the size of the mapped file in bytes
func (mf *MappedFile) Size() int {
	return mf.size
}
