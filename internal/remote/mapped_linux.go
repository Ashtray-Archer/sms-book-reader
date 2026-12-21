package remote

import (
	"errors"
	"os"
	"syscall"
)

// Source cache updates use atomic replacement. Never truncate a mapped file.
func mappedSource(path string) ([]byte, func(), error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, nil, e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return nil, nil, e
	}
	if info.Size() < 1 || info.Size() > maxSourceBytes {
		return nil, nil, errors.New("invalid cached length")
	}
	b, e := syscall.Mmap(int(f.Fd()), 0, int(info.Size()), syscall.PROT_READ, syscall.MAP_PRIVATE)
	if e != nil {
		return nil, nil, e
	}
	return b, func() { syscall.Munmap(b) }, nil
}
