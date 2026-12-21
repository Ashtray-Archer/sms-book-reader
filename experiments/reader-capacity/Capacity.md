# One small host for the SMS reader

19 December 2026 • [PR 11 source](https://github.com/Ashtray-Archer/sms-book-reader/tree/135deb39e5de617dddacaa527fca10dbe33d0747)

A thousand people at 100 turns a day is a modest server workload. I would test a single EU CX23 against a 125 callback/s peak budget. That budget covers roughly 10,000 daily readers with a tenfold peak and 5% extra callbacks. A single default US toll-free SMS sender would already struggle with the evening traffic of 1,000 such readers.

## What was measured locally

Go 1.24.2, Linux amd64, virtual AMD EPYC 9V74, ext4. The driver and the service shared affinity to two logical CPUs, with GOMAXPROCS=2 in the service. No 4 GB memory cap. This host has its own virtual disk and scheduling. The tests use normal-mode Nostromo through the signed callback path. Ranges below cover three runs. Throughput and latency are rounded independently. The server processes real state on disk and returns XML to the local client.

| Work | In flight up to | Callbacks per run | Completed/s | p99 ms |
|---|---:|---:|---:|---:|
| First book for new senders, warm edition | 16 | 512 | 1,401–2,346 | 27–37 |
| Next, saved history | 1 | 2,048 | 199–436 | 8–19 |
| Next | 4 | 2,048 | 640–781 | 20–31 |
| Next | 16 | 2,048 | 1,184–1,355 | 35–60 |
| Next | 64 | 2,048 | 1,268–1,507 | 107–310 |
| Next | 128 | 2,048 | 1,286–1,405 | 244–306 |
| Next | 256 | 2,048 | 967–1,322 | 596–741 |
| Recent duplicate, 512 senders | 16 | 2,048 | 4,534–5,612 | 11–23 |

**Fixed arrival test.** A separate one-minute run scheduled 125 fresh advances per second. All 7,500 completed in 60.026 s. Median latency from scheduled arrival was 5.58 ms, p95 86.64 ms, p99 251.69 ms and maximum 409.29 ms. This supports a provisional 125/s test target if a 500 ms local p99 is acceptable. It does not establish sustained VM performance. Other jobs shared the host during parts of the experiments.

The runs passed all assertions. Each 32-way identical delivery advanced once. Restart through replay and reread took 93–104 ms. First opening from cached source took 103–164 ms in these three runs. A forced collision among 16 unique senders took 292–311 ms for the last one. These short tests point to a latency problem as concurrency rises. They cannot isolate CPU from sync stalls. Full-book checksum tests independently verify the passage sequence in both modes.

## Capacity arithmetic

The [EU CX23](https://www.hetzner.com/cloud/cost-optimized/) has two shared vCPUs, 4 GB RAM, 40 GB NVMe and 20 TB included traffic. A [December price check](https://vps.here/hetzner/cx23/) puts it at €5.49/month before VAT, IPv4 and backups. At 10,000 daily readers and even 10 kB egress per turn, roughly 300 GB/month would fit easily. No VM was rented. The estimates below require validation on the intended host.

| Daily readers | Average turns/s | Peak callbacks/s with retries | Peak toll-free segments/s |
|---:|---:|---:|---:|
| 1,000 | 1.16 | 12.15 | 22.4 |
| 5,000 | 5.79 | 60.76 | 112.0 |
| 10,000 | 11.57 | 121.53 | 223.9 |

Multiply daily readers by 100/86,400. Multiply by 10 for an assumed peak, then by 1.05 for inbound webhook retries. Outbound assumes one delivered reply per original turn. For a measured safe budget B, daily readers ≈ 864 × B / (peak factor × retry multiplier). A host supporting only 25/s under those assumptions still serves about 2,057 daily readers. At a 30-fold peak, 125/s serves about 3,429. Simultaneous callbacks depend on duration. At 122/s and a hypothetical 20 ms mean, about 2.4 would be in flight on average. A synchronized burst of 256 is a different case.

### Files and memory

* internal/remote/source.go coalesces each edition load. Successful parses remain in memory until exit. The 4 MiB source limit applies per fetched file. A cache miss can hold a sender lock during a fetch with a 15-second client timeout. Cache preparation runs in another process, so it primes disk only.
* Across three runs the service used about 7 MiB on startup, 29–31 MiB after the load sweep and 57–60 MiB after requesting all 32 titles in a restarted service. The cache directory occupied about 16 MB of logical bytes. RSS excludes kernel file cache. More editions can grow memory independently of reader count.
* internal/remote/state.go reads and rewrites the full private JSON file for each fresh reading ID. An atomic replacement syncs the temporary file, renames it, then attempts a directory sync. A recent matching receipt skips the write. Only 32 replies are retained per sender. Older duplicate IDs may advance again. Navigation stores offsets with 20 steps per history stack per book. More books, long replies and pending notes increase file sizes.
* After 64 turns each of 512 identical trajectories used 13,712 bytes logical and 16,384 allocated. At a deliberately larger 32 KiB allowance per saved reader, 100,000 cost 3.28 GB and 500,000 cost 16.38 GB. Reserving 20 GB for states implies roughly 610,000 at that size or 305,000 at 64 KiB. These are storage scenarios. Check free inodes, directory performance, backup duration and actual state percentiles before scaling. One million turns/day at 13,712 bytes means 13.7 GB/day of logical rewrites before filesystem overhead, with little net growth once histories fill.
* internal/remote/state_lock_flock.go uses the first sender hash byte for 256 stable lock files. Unrelated readers can wait in 20 ms increments. Each waiter holds a descriptor. The service locks before loading, deduplicating, generating the answer and saving. A replay can still return another outbound message. Bookmark idempotence does not guarantee exactly-once delivery.

### What to change first

Keep one long-running Go service behind HTTPS. Prepare pinned books on disk, warm popular editions in the serving process, and keep private reader files on local storage with tested off-host backups. Bound active requests at the proxy and measure queue age. Start testing around 16–32 concurrent workers. Record lock wait and sync times separately. If locks dominate, increase the stripe count consistently across processes during a stopped migration or use per-sender locks in a strictly single writer process. If filesystem time dominates, benchmark compact JSON and faster local storage while preserving sync. Shard reader directories by hash prefix when directory scans or backups become expensive. If carrier queues grow, address sender throughput or transport pricing first.

## US SMS economics

[Twilio rates](https://www.twilio.com/en-us/sms/pricing/us) are illustrated at $0.0083 per inbound and outbound segment. [Toll-free multipart limits](https://www.twilio.com/docs/glossary/what-sms-character-limit) are 152 GSM septets or 66 UTF-16 units instead of 153/67. Single segments use 160/70. The six complete readings weight books by actual turns, with Nostromo dominating. No control traffic, failed deliveries, duplicate sends, number rental, registration, taxes, discounts or carrier surcharges are priced here.

| Same six complete works | Text turns | Outbound segments | Both directions at flat rates |
|---|---:|---:|---:|
| Normal, standard counter | 11,049 | 21,188 | $267.57 |
| Normal, toll-free counter | 11,049 | 21,376 | $269.13 |
| Single segment | 20,717 | 20,717 | $343.90 |

One short command per turn gives $2,436/day for 100,000 normal turns at the toll-free mix. The [default 3 outbound segments/s](https://www.twilio.com/docs/messaging/guides/best-practices-at-scale) works out to about 1.55 normal replies/s. That is about 1,340 readers spending 100 turns evenly over 24 hours, or 447 if concentrated in eight hours, before headroom. At a tenfold peak, about 134 fit without accumulating a queue. A 100-reply burst takes about 64 seconds of sender time at the measured mix. US 10DLC throughput depends on registration. Confirm actual rates and segment logs with the provider. A different gateway changes the economics completely.
