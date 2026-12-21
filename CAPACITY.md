# 100,000 reading sessions on one process

This experimental Linux backend is opt-in. The original per-reader JSON layout remains the default. Use a new private SMS_READER_HOME. Never use both modes against one home, truncate a mapped cache entry in place, or point an older executable at journal data. There is no automatic migration. Book sources are still verified. The Linux loader maps source bytes for parsing and releases the mapping afterwards. Parsed editions and standard passage boundaries, including both SMS cut positions, remain in memory.

Set SMS_JOURNAL=1 for a single writer with 4,096 transaction lock stripes. Each fresh callback appends a checksummed frame carrying the sender digest, bookmark state and only its new receipt. Single-book navigation uses 12 bytes per page plus metadata. Complex state uses compact JSON. Up to 128 callbacks share a sync after a collection window of up to 2 ms. No acknowledgement precedes a successful sync. A write or sync failure prevents further successful writes until restart. Retried IDs are checked against the last 32 receipts. Duplicate responses can still result in duplicate SMS delivery.

An incomplete final frame is removed on restart. Checksum errors stop recovery. The HTTP server checks once per minute for a 4 GiB log. It snapshots immutable state, writes a private replacement, catches up with new commits, briefly freezes for the final tail, syncs and atomically replaces the journal. Keep space for both files. A crash during replacement can leave an unused .checkpoint-* file. There is no encryption or expiry of inactive accounts. Memory grows with registered readers and retained replies. This design needs a longer run through multiple full checkpoints before production use. If the live set itself approaches 4 GiB, revisit memory and checkpoint policy.

## Reproduction

Use Go 1.24.2 on Linux with taskset. Run at the repository root. The base commit is 135deb39e5de617dddacaa527fca10dbe33d0747 on feature/first-books-by-text. The included patch applies to that commit. The source directory already includes the changes.

```sh
go test ./...
go vet ./...
go test -race ./internal/remote
go build -o reader-bin ./cmd/remote-reader
go build -o driver-bin ./cmd/capacity
export SMS_READER_HOME="$PWD/fixture"
./reader-bin cache-books
export SMS_READER_COMPLETE_CACHE="$SMS_READER_HOME/remote"
SMS_TEST_JOURNAL=1 SMS_READER_COMPLETE=1 go test -parallel 12 -count=1 -v -run '^TestCompleteBooksThroughSMS$' ./internal/remote
export GOMEMLIMIT=3000MiB READER_CPUS=0,1
SMS_JOURNAL=1 FLEET=1 taskset -c 2-6 ./driver-bin ./reader-bin "$SMS_READER_COMPLETE_CACHE"
SMS_JOURNAL=1 MATURE=1 taskset -c 2-6 ./driver-bin ./reader-bin "$SMS_READER_COMPLETE_CACHE"
SMS_JOURNAL=1 COMPARE=1 taskset -c 2-6 ./driver-bin ./reader-bin "$SMS_READER_COMPLETE_CACHE"
```

For the baseline COMPARE run, omit SMS_JOURNAL and pass a remote-reader executable built from the original commit. Adjust CPU numbers to the host. On a rented two-CPU VM, use a separate client for an independent network test or run both processes on the available CPUs and report the difference. Only fixture preparation needs internet access. The driver starts a loopback service with synthetic phone numbers and a dummy token, signs form requests, validates the XML reply and cleans its disposable state. No paid messages are sent. The load driver expects Linux /proc and taskset.

## Interpretation

FLEET opens 100,000 different sender accounts on Nostromo and advances them across five rounds. Each round offers one callback every 300 microseconds, staggered across 30 seconds, with at most 256 workers. Latency includes scheduler lag and queued work. Rounds drain before the next begins. A separate control reader supplies the expected text. After round four the driver kills the service between transactions, restarts it, replays each sender's third SID and checks both replies and unchanged journal length before advancing again.

MATURE clones a real turn-40 trajectory into a checkpoint with distinct sender hashes and message IDs. It times two further rounds with 20 navigation steps and 32 receipts already present. The initial four million turns are simulated by seeding, not timed. COMPARE starts with 512 readers at turn 40 and performs 8,192 closed-loop advances at each worker level. The comparison is for the full change set. It cannot assign speedups to individual changes.

The server had GOMAXPROCS=2 and two logical CPUs. The client ran on other CPUs. This was a shared virtual AMD EPYC host with ext4 and more RAM than the CX23. GOMEMLIMIT is a soft Go runtime budget. Some runs overlapped on disjoint server CPUs with shared storage. No public TLS, real gateway, carrier delivery, power loss or simultaneous mass arrival was tested. The early packed fleet run preceded the addition of live compaction and a separate writer lock. The mature and comparison runs used the checkpoint-capable build. The 4 GiB trigger was never reached in the fleet runs. A smaller concurrent race test explicitly exercises checkpoint and recovery.
