# SMS reader capacity experiment • 19 December 2026

Linux, Go 1.23 or newer. The driver uses only the standard library and the reader's own segment counter. Start with a clean copy of the indicated PR commit. From this unpacked directory run the following commands. Use two available logical CPU IDs in place of 0,1 if needed.

```sh
git clone --branch feature/first-books-by-text https://github.com/Ashtray-Archer/sms-book-reader.git source
git -C source checkout --detach 135deb39e5de617dddacaa527fca10dbe33d0747
cp -r cmd/capacity source/cmd/
cd source
go test ./...
go vet ./...
go build -o remote-reader ./cmd/remote-reader
go build -o capacity ./cmd/capacity
export SMS_READER_HOME="$PWD/fixture"
./remote-reader cache-books
export SMS_READER_COMPLETE_CACHE="$SMS_READER_HOME/remote"
export SMS_READER_COMPLETE=1
go test -count=1 -v -run '^TestCompleteBooksThroughSMS$' ./internal/remote
taskset -c 0,1 ./capacity ./remote-reader "$SMS_READER_COMPLETE_CACHE"
PACED=1 taskset -c 0,1 ./capacity ./remote-reader "$SMS_READER_COMPLETE_CACHE"
```

Repeat the ordinary driver three times. Only cache preparation needs publisher access. Here all 32 pinned source files were downloaded to their catalog cache paths and verified with git hash-object before use. The test server uses a dead HTTPS proxy for missing books, binds to a random loopback port and uses a dummy token. Never point it at production state. The test creates a fresh temporary directory under the working directory for real file writes and links only the fixture books. Run it on the target filesystem. The log's “disk” case starts with an empty Go edition map and an existing source file. The kernel page cache was never flushed.

For the US toll-free sensitivity check, run the following from source with the exports above. The overlay changes only the test's count of multipart units. No production file changes.

```sh
sed 's/160, 153/160, 152/;s/70, 67/70, 66/' internal/sms/length.go > ../toll.go
printf '{"Replace":{"%s/internal/sms/length.go":"%s/../toll.go"}}' "$PWD" "$PWD" > ../overlay.json
go test -overlay ../overlay.json -count=1 -v -run '^TestCompleteBooksThroughSMS$' ./internal/remote
```

## Reading the logs

The driver starts the unmodified serve-twilio executable, generates signed form submissions, checks HTTP 200 and exactly one nonempty XML message, and fails fast on error. It times the full loopback round trip including client work. No reverse proxy, public TLS, live gateway, carrier or actual phone participates. Each worker waits for its reply before submitting again except in PACED mode. Worker count caps requests in flight. It does not count idle readers.

Each ordinary run creates 512 senders on Nostromo, advances each 39 times, then cycles over the same senders at six concurrency levels, four more turns per sender per level. Each sender belongs to one worker within a phase. The pages differ across levels. At turn 64 the driver checks bookmark history, receipt count and agreement across readers. It compares saved bytes before and after 2,048 retries. It kills the server between completed transactions and checks replay and reread after relaunch. A simultaneous 32-copy delivery of one new SID must advance exactly once relative to a control reader. The collision case deliberately selects 16 different phone numbers with the same first hash byte. Finally, each book is requested once in the restarted process. RSS and high water are from the server's /proc status, excluding the driver.

PACED mode uses the first 64 of 512 new readers, seeds to turn 40 and schedules 7,500 new advances at 8 ms intervals. Latency starts at the scheduled arrival, including scheduler delay. This mode checks successful replies and retained receipt counts. Neither run simulates a power loss, a slow network fetch, a long soak, a million-file directory or a mixed workload of literary queries.

Before accepting a production budget, repeat on the rented VM with real storage and representative books. Include a sustained peak window, a replay spike, CPU steal, free blocks and inodes, sync latency and p99 callback time. Observe actual segment counts, outbound queue age and handset delivery separately. Do not run the synthetic load through a paid gateway.
