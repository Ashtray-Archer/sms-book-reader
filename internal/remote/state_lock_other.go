//go:build !darwin && !dragonfly && !freebsd && !linux && !netbsd && !openbsd

package remote

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"sync"
)

// Hosts without the flock implementation retain single-process operation.
var localLocks [256]sync.Mutex

func (s Store) lock(ctx context.Context, sender string) (func(), error) {
	key := sha256.Sum256([]byte(sender))
	lock := &localLocks[key[0]]
	lock.Lock()
	if err := ctx.Err(); err != nil {
		lock.Unlock()
		return nil, err
	}
	return lock.Unlock, nil
}
func exclusive(*os.File) error { return errors.New("journal requires flock") }
