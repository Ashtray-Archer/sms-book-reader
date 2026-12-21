package remote

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// A single writer serializes commits. Each stripe protects the entire
// load/answer/save transaction and the index for its own senders.
type Journal struct {
	path       string
	lock       *os.File
	compacting sync.Mutex
	file       *os.File
	stripes    [4096]stripe
	queue      chan commit
	closed     chan struct{}
}
type stripe struct {
	sync.Mutex
	entries map[[32]byte]snapshot
}
type snapshot struct {
	data   []byte
	recent []Receipt
}
type commit struct {
	frame  []byte
	result chan error
}

func (j *Journal) stripe(k [32]byte) *stripe {
	return &j.stripes[binary.LittleEndian.Uint16(k[:])%4096]
}
func (s *stripe) put(k [32]byte, v snapshot) {
	if s.entries == nil {
		s.entries = make(map[[32]byte]snapshot)
	}
	s.entries[k] = v
}
func (j *Journal) load(sender string) (*State, error) {
	k := sha256.Sum256([]byte(sender))
	v := j.stripe(k).entries[k]
	st := &State{Bookmarks: make(map[string]bookmark)}
	if v.data != nil {
		if err := decodeState(v.data, st); err != nil {
			return nil, err
		}
	}
	st.Recent = v.recent[:len(v.recent):len(v.recent)]
	return st, nil
}

// A record holds one sender digest, a compact state and only the new
// receipt. The fixed header protects the length independently of the body.
func frame(k [32]byte, data []byte, receipt []byte) ([]byte, error) {
	n := 36 + len(data) + len(receipt)
	if n > 16<<20 {
		return nil, errors.New("journal record too large")
	}
	b := make([]byte, 12+n)
	le := binary.LittleEndian
	le.PutUint32(b, uint32(n))
	le.PutUint32(b[4:], crc32.ChecksumIEEE(b[:4]))
	copy(b[12:], k[:])
	le.PutUint32(b[44:], uint32(len(data)))
	copy(b[48:], data)
	copy(b[48+len(data):], receipt)
	le.PutUint32(b[8:], crc32.ChecksumIEEE(b[12:]))
	return b, nil
}
func (j *Journal) save(sender string, st *State, withID bool) error {
	k := sha256.Sum256([]byte(sender))
	data, e := encodeState(*st)
	if e != nil {
		return e
	}
	var r []byte
	if withID {
		r, e = json.Marshal(st.Recent[len(st.Recent)-1])
		if e != nil {
			return e
		}
	}
	b, e := frame(k, data, r)
	if e != nil {
		return e
	}
	c := commit{b, make(chan error, 1)}
	j.queue <- c
	if e = <-c.result; e != nil {
		return e
	}
	j.stripe(k).put(k, snapshot{data, st.Recent})
	return nil
}
func (j *Journal) write() {
	defer close(j.closed)
	var failure error
	var buf bytes.Buffer
	for first := range j.queue {
		batch := []commit{first}
		timer := time.NewTimer(2 * time.Millisecond)
	collect:
		for len(batch) < 128 {
			select {
			case c, ok := <-j.queue:
				if !ok {
					break collect
				}
				batch = append(batch, c)
			case <-timer.C:
				break collect
			}
		}
		timer.Stop()
		buf.Reset()
		for _, c := range batch {
			buf.Write(c.frame)
		}
		if failure == nil {
			_, failure = j.file.Write(buf.Bytes())
			if failure == nil {
				failure = j.file.Sync()
			}
		}
		for _, c := range batch {
			c.result <- failure
		}
	}
}

// Stop accepting requests and drain handlers before Close.
func (j *Journal) Close() error {
	close(j.queue)
	<-j.closed
	defer j.lock.Close()
	return j.file.Close()
}
func (j *Journal) replay() error {
	r := bufio.NewReaderSize(j.file, 256<<10)
	var offset int64
	bad := errors.New("invalid reader journal")
	le := binary.LittleEndian
	for {
		var h [12]byte
		_, e := io.ReadFull(r, h[:])
		if e == io.EOF {
			return nil
		}
		if e == io.ErrUnexpectedEOF {
			break
		}
		if e != nil {
			return e
		}
		n := le.Uint32(h[:])
		if n < 36 || n > 16<<20 || crc32.ChecksumIEEE(h[:4]) != le.Uint32(h[4:]) {
			return bad
		}
		b := make([]byte, n)
		_, e = io.ReadFull(r, b)
		if e == io.EOF || e == io.ErrUnexpectedEOF {
			break
		}
		if e != nil {
			return e
		}
		if crc32.ChecksumIEEE(b) != le.Uint32(h[8:]) {
			return bad
		}
		k := [32]byte(b[:32])
		size := le.Uint32(b[32:])
		if size > n-36 {
			return bad
		}
		s := j.stripe(k)
		v := s.entries[k]
		v.data = bytes.Clone(b[36 : 36+size])
		if decodeState(v.data, new(State)) != nil {
			return bad
		}
		if size < n-36 && b[36+size] == '[' {
			if json.Unmarshal(b[36+size:], &v.recent) != nil || len(v.recent) > maxReceipts {
				return bad
			}
		} else if size < n-36 {
			var rec Receipt
			if json.Unmarshal(b[36+size:], &rec) != nil {
				return bad
			}
			v.recent = append(v.recent, rec)
			if len(v.recent) > maxReceipts {
				v.recent = v.recent[1:]
			}
		}
		s.put(k, v)
		offset += 12 + int64(n)
	}
	if e := j.file.Truncate(offset); e != nil {
		return e
	}
	return j.file.Sync()
}
func OpenJournal(dir string) (*Journal, error) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	if _, e := os.Stat(filepath.Join(dir, "readers")); !os.IsNotExist(e) {
		return nil, errors.New("use a fresh journal directory")
	}
	lock, e := os.OpenFile(filepath.Join(dir, "writer.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e = exclusive(lock); e != nil {
		lock.Close()
		return nil, e
	}
	path := filepath.Join(dir, "turns.v1")
	f, e := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0600)
	if e != nil {
		lock.Close()
		return nil, e
	}
	j := &Journal{path: path, lock: lock, file: f, queue: make(chan commit, 256), closed: make(chan struct{})}
	e = j.replay()
	if e == nil {
		var d *os.File
		d, e = os.Open(dir)
		if e == nil {
			e = d.Sync()
			d.Close()
		}
	}
	if e != nil {
		f.Close()
		lock.Close()
		return nil, e
	}
	go j.write()
	return j, nil
}

// Freeze only long enough to take immutable references and a log cut.
// The writer never acquires stripes. No save can be pending once all are held.
func (j *Journal) freeze() func() {
	for i := range j.stripes {
		j.stripes[i].Lock()
	}
	return func() {
		for i := range j.stripes {
			j.stripes[i].Unlock()
		}
	}
}
func (j *Journal) Compact() error {
	j.compacting.Lock()
	defer j.compacting.Unlock()
	unlock := j.freeze()
	info, e := j.file.Stat()
	if e != nil {
		unlock()
		return e
	}
	index := make(map[[32]byte]snapshot)
	for i := range j.stripes {
		for k, v := range j.stripes[i].entries {
			index[k] = v
		}
	}
	unlock()
	path := j.path
	dir := filepath.Dir(path)
	f, e := os.CreateTemp(dir, ".checkpoint-*")
	if e != nil {
		return e
	}
	installed := false
	defer func() {
		if !installed {
			f.Close()
			os.Remove(f.Name())
		}
	}()
	w := bufio.NewWriterSize(f, 256<<10)
	for k, v := range index {
		var receipts []byte
		if len(v.recent) > 0 {
			receipts, e = json.Marshal(v.recent)
			if e != nil {
				return e
			}
		}
		record, e := frame(k, v.data, receipts)
		if e != nil {
			return e
		}
		if _, e = w.Write(record); e != nil {
			return e
		}
	}
	if e = w.Flush(); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	// Catch up with concurrent commits before pausing for the final tail.
	offset := info.Size()
	copyTail := func() error {
		current, e := j.file.Stat()
		if e != nil {
			return e
		}
		count := current.Size() - offset
		_, e = io.CopyN(f, io.NewSectionReader(j.file, offset, count), count)
		offset += count
		return e
	}
	if e = copyTail(); e != nil {
		return e
	}
	defer j.freeze()()
	if e = copyTail(); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = os.Rename(f.Name(), path); e != nil {
		return e
	}
	installed = true
	old := j.file
	j.file = f
	old.Close()
	d, e := os.Open(dir)
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}
