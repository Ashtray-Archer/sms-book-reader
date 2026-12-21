// Linux loopback driver. Run from the repository root with a disposable cache copy.
package main

import (
	"bufio"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"github.com/isomorphisms/sms-book-reader/internal/sms"
	"hash/crc32"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

const public = "https://reader.example/twilio/inbound"
const token = "capacity-fixture"

var endpoint, home string
var server *exec.Cmd
var client = &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 300, MaxIdleConns: 300}, Timeout: 15 * time.Second}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func start() {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	check(e)
	addr := l.Addr().String()
	l.Close()
	endpoint = "http://" + addr + "/twilio/inbound"
	cpus := os.Getenv("READER_CPUS")
	if cpus == "" {
		cpus = "0,1"
	}
	server = exec.Command("taskset", "-c", cpus, os.Args[1], "serve-twilio", addr)
	server.Env = append(os.Environ(), "GOMAXPROCS=2", "SMS_READER_HOME="+home, "SMS_BOOK_TWILIO_URL="+public, "TWILIO_AUTH_TOKEN="+token, "HTTPS_PROXY=http://127.0.0.1:1", "NO_PROXY=")
	server.Stderr = os.Stderr
	check(server.Start())
	for i := 0; i < 6000; i++ {
		c, e := net.DialTimeout("tcp", addr, time.Second)
		if e == nil {
			c.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	panic("startup")
}
func stop()              { client.CloseIdleConnections(); server.Process.Kill(); server.Wait() }
func phone(i int) string { return fmt.Sprintf("+1202%07d", i) }
func turn(i, id int, body string) string {
	from, to := phone(i), "+12025550124"
	sid := fmt.Sprintf("SM%016x%016x", i, id)
	form := url.Values{"Body": {body}, "From": {from}, "MessageSid": {sid}, "To": {to}}
	mac := hmac.New(sha1.New, []byte(token))
	fmt.Fprint(mac, public, "Body", body, "From", from, "MessageSid", sid, "To", to)
	req, e := http.NewRequest("POST", endpoint, strings.NewReader(form.Encode()))
	check(e)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Twilio-Signature", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	r, e := client.Do(req)
	check(e)
	defer r.Body.Close()
	b, e := io.ReadAll(r.Body)
	check(e)
	var out struct {
		Messages []string `xml:"Message"`
	}
	if r.StatusCode != 200 || xml.Unmarshal(b, &out) != nil || len(out.Messages) != 1 || out.Messages[0] == "" {
		panic(string(b))
	}
	return out.Messages[0]
}
func state(i int) string {
	return filepath.Join(home, "remote", "readers", fmt.Sprintf("%x.json", sha256.Sum256([]byte(phone(i)))))
}
func read(p string) []byte { b, e := os.ReadFile(p); check(e); return b }
func memory() {
	for _, s := range strings.Split(string(read(fmt.Sprintf("/proc/%d/status", server.Process.Pid))), "\n") {
		if strings.HasPrefix(s, "VmRSS") || strings.HasPrefix(s, "VmHWM") {
			fmt.Print(" ", s)
		}
	}
	fmt.Println()
}
func batch(label string, c, n int, work func(int) string) {
	d := make([]time.Duration, n)
	seg := make([]int, n)
	var ready, done sync.WaitGroup
	ready.Add(c)
	done.Add(c)
	gate := make(chan struct{})
	for w := 0; w < c; w++ {
		go func(w int) {
			defer done.Done()
			ready.Done()
			<-gate
			for j := w; j < n; j += c {
				t := time.Now()
				reply := work(j)
				d[j] = time.Since(t)
				seg[j] = sms.SegmentCount(reply)
			}
		}(w)
	}
	ready.Wait()
	t := time.Now()
	close(gate)
	done.Wait()
	seconds := time.Since(t).Seconds()
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	total := 0
	for _, v := range seg {
		total += v
	}
	fmt.Printf("%s %d %d %.3f %.1f %.2f %.2f %.2f %.2f %d\n", label, c, n, seconds, float64(n)/seconds, d[(n*50-1)/100].Seconds()*1000, d[(n*95-1)/100].Seconds()*1000, d[(n*99-1)/100].Seconds()*1000, d[n-1].Seconds()*1000, total)
}
func main() {
	if len(os.Args) != 3 {
		panic("capacity /path/to/remote-reader /path/to/cache-root")
	}
	var e error
	home, e = os.MkdirTemp(".", "capacity-")
	check(e)
	defer os.RemoveAll(home)
	books, e := filepath.Abs(filepath.Join(os.Args[2], "books"))
	check(e)
	check(os.Mkdir(filepath.Join(home, "remote"), 0700))
	check(os.Symlink(books, filepath.Join(home, "remote", "books")))
	start()
	defer stop()
	if os.Getenv("MATURE") == "1" {
		mature()
		return
	}
	if os.Getenv("FLEET") == "1" {
		fleet()
		return
	}
	memory()
	fmt.Println("case workers turns seconds rps p50_ms p95_ms p99_ms max_ms segments")
	batch("disk", 1, 1, func(j int) string {
		r := turn(90000, 1, "1")
		if !strings.HasPrefix(r, "In the time of Spanish rule") {
			panic(r)
		}
		return r
	})
	const readers = 512
	last := make([]string, readers)
	ids := make([]int, readers)
	batch("new", 16, readers, func(i int) string { last[i] = turn(i, 1, "1"); ids[i] = 1; return last[i] })
	if os.Getenv("PACED") == "1" {
		paced()
		return
	}
	next := func(j int) string { i := j % readers; ids[i]++; last[i] = turn(i, ids[i], "0"); return last[i] }
	batch("fill", 16, readers*39, next)
	if os.Getenv("COMPARE") == "1" {
		for _, c := range []int{16, 64} {
			batch("warm", c, 8192, next)
		}
		memory()
		return
	}
	for _, c := range []int{1, 4, 16, 64, 128, 256} {
		batch("warm", c, 2048, next)
	}
	memory()
	before := make([]string, readers)
	var size, alloc int64
	for i := range before {
		before[i] = string(read(state(i)))
		fi, e := os.Stat(state(i))
		check(e)
		size += fi.Size()
		alloc += fi.Sys().(*syscall.Stat_t).Blocks * 512
		var st struct {
			Recent    []json.RawMessage
			Bookmarks map[string]struct{ Trail []json.RawMessage }
		}
		check(json.Unmarshal([]byte(before[i]), &st))
		if len(st.Recent) != 32 || len(st.Bookmarks["nostromo"].Trail) != 20 || last[i] != last[0] {
			panic("state mismatch")
		}
	}
	fmt.Println("mean bytes logical/allocated", size/readers, alloc/readers)
	retry := func(j int) string {
		i := j % readers
		r := turn(i, ids[i], "0")
		if r != last[i] {
			panic("changed retry")
		}
		return r
	}
	batch("retry", 16, 2048, retry)
	for i := range before {
		if before[i] != string(read(state(i))) {
			panic("retry advanced")
		}
	}
	stop()
	t := time.Now()
	start()
	retry(0)
	if turn(0, 999, "00") != last[0] {
		panic("restart")
	}
	fmt.Println("restart through retry and reread", time.Since(t))
	expected := turn(1, 1000, "0")
	batch("sameSID", 32, 32, func(j int) string {
		r := turn(0, 1000, "0")
		if r != expected {
			panic("duplicate")
		}
		return r
	})
	if turn(0, 1001, "0") != turn(1, 1001, "0") {
		panic("double advance")
	}
	bucket := []int{}
	for i := 100000; len(bucket) < 16; i++ {
		if sha256.Sum256([]byte(phone(i)))[0] == 0 {
			bucket = append(bucket, i)
		}
	}
	batch("collision", 16, 16, func(i int) string { return turn(bucket[i], 1, "1") })
	batch("catalog", 1, 32, func(i int) string { return turn(80000+i, 1, fmt.Sprint(i+1)) })
	memory()
}

// Open loop. Count scheduler lag and any backlog against the latency budget.
func paced() {
	const n = 7500
	for j := 2; j <= 40; j++ {
		batchSeed(j)
	}
	lat := make([]time.Duration, n)
	var done sync.WaitGroup
	done.Add(n)
	start := time.Now()
	for j := 0; j < n; j++ {
		due := start.Add(time.Duration(j) * 8 * time.Millisecond)
		time.Sleep(time.Until(due))
		go func(j int, due time.Time) { defer done.Done(); turn(j%64, 10000+j, "0"); lat[j] = time.Since(due) }(j, due)
	}
	done.Wait()
	elapsed := time.Since(start)
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	fmt.Println("125/sec", n, "elapsed", elapsed, "p50 p95 p99 max", lat[3749], lat[7124], lat[7424], lat[n-1])
	for i := 0; i < 64; i++ {
		var st struct{ Recent []struct{ ID string } }
		check(json.Unmarshal(read(state(i)), &st))
		if len(st.Recent) != 32 {
			panic("missing receipts")
		}
	}
	memory()
}
func batchSeed(id int) {
	var wg sync.WaitGroup
	wg.Add(8)
	for w := 0; w < 8; w++ {
		go func(w int) {
			defer wg.Done()
			for i := w; i < 64; i += 8 {
				turn(i, id, "0")
			}
		}(w)
	}
	wg.Wait()
}

func fleet() {
	const n = 100000
	// Independent control reader produces the expected sequence.
	expected := []string{turn(n, 1, "1")}
	for i := 2; i <= 5; i++ {
		expected = append(expected, turn(n, i, "0"))
	}
	for round := 1; round <= 5; round++ {
		cmd := "0"
		if round == 1 {
			cmd = "1"
		}
		runRound(round, cmd, expected[round-1])
		if round == 4 && os.Getenv("SMS_JOURNAL") == "1" {
			p := filepath.Join(home, "remote", "turns.v1")
			fi, e := os.Stat(p)
			check(e)
			fmt.Println("journal bytes", fi.Size())
			stop()
			restart := time.Now()
			start()
			fmt.Println("restarted", time.Since(restart))
			batch("retry", 64, n, func(i int) string {
				r := turn(i, 3, "0")
				if r != expected[2] {
					panic("retry")
				}
				return r
			})
			after, e := os.Stat(p)
			check(e)
			if after.Size() != fi.Size() {
				panic("retry appended")
			}
		}
	}
}

// Seed a checkpoint from one real trajectory. Change sender keys and SIDs,
// retaining the same passages and command hashes. No timed requests are cloned.
func mature() {
	const n = 100000
	turn(n, 1, "1")
	for i := 2; i <= 40; i++ {
		turn(n, i, "0")
	}
	stop()
	path := filepath.Join(home, "remote", "turns.v1")
	b := read(path)
	var data []byte
	var receipts []json.RawMessage
	le := binary.LittleEndian
	for len(b) > 0 {
		end := 12 + int(le.Uint32(b))
		cut := 48 + int(le.Uint32(b[44:]))
		data = b[48:cut]
		receipts = append(receipts, b[cut:end])
		b = b[end:]
	}
	raw, e := json.Marshal(receipts[len(receipts)-32:])
	check(e)
	if len(receipts) != 40 {
		panic("seed")
	}
	f, e := os.CreateTemp(filepath.Dir(path), "seed")
	check(e)
	w := bufio.NewWriterSize(f, 1<<20)
	frame := make([]byte, 48+len(data)+len(raw))
	le.PutUint32(frame, uint32(len(frame)-12))
	le.PutUint32(frame[4:], crc32.ChecksumIEEE(frame[:4]))
	le.PutUint32(frame[44:], uint32(len(data)))
	copy(frame[48:], data)
	prefix := fmt.Sprintf("SM%016x", n)
	for i := 0; i <= n; i++ {
		k := sha256.Sum256([]byte(phone(i)))
		copy(frame[12:], k[:])
		copy(frame[48+len(data):], strings.ReplaceAll(string(raw), prefix, fmt.Sprintf("SM%016x", i)))
		le.PutUint32(frame[8:], crc32.ChecksumIEEE(frame[12:]))
		_, e = w.Write(frame)
		check(e)
	}
	check(w.Flush())
	check(f.Sync())
	check(f.Close())
	check(os.Rename(f.Name(), path))
	fmt.Println("seed bytes per reader", len(frame))
	restart := time.Now()
	start()
	fmt.Println("replay", time.Since(restart))
	memory()
	for round := 41; round <= 42; round++ {
		expected := turn(n, round, "0")
		runRound(round, "0", expected)
		fi, e := os.Stat(path)
		check(e)
		fmt.Println("journal", fi.Size())
	}
}

func runRound(round int, cmd, expected string) {
	const n = 100000
	lat := make([]time.Duration, n)
	jobs := make(chan int, n)
	var done sync.WaitGroup
	done.Add(256)
	t := time.Now()
	for w := 0; w < 256; w++ {
		go func() {
			defer done.Done()
			for i := range jobs {
				if turn(i, round, cmd) != expected {
					panic("wrong page")
				}
				lat[i] = time.Since(t) - time.Duration(i)*300*time.Microsecond
			}
		}()
	}
	for i := 0; i < n; i++ {
		time.Sleep(time.Duration(i)*300*time.Microsecond - time.Since(t))
		jobs <- i
	}
	close(jobs)
	done.Wait()
	elapsed := time.Since(t)
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	fmt.Println("round", round, n, elapsed, "rps", float64(n)/elapsed.Seconds(), "p50 p95 p99 max", lat[49999], lat[94999], lat[98999], lat[n-1])
	memory()
}
