//go:build !linux

package remote

import "os"

func mappedSource(path string) ([]byte, func(), error) { b, e := os.ReadFile(path); return b, nil, e }
