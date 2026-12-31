# Live view and diagnostic reports

[中文](live.zh-CN.md) · [Home](../README.md)

| Question | Command | What to look for |
| --- | --- | --- |
| Which resources are busy? | `lyncea top` | Alerts and gaps, then load, pressure and processes |
| Which process uses CPU? | `lyncea top --panel process --interval 1s` | CPU first, RSS as tie breaker. One busy core is 100%. |
| Are drops still increasing? | `lyncea top --panel network` | + indicates a window delta. TOTAL is cumulative. TW means TIME_WAIT. |
| Which disk is busy? | `lyncea top --panel disk` | Mount capacity and device rates are independent. |
| Which units failed? | `lyncea top --panel services` | Failed systemd units, including non-service units |
| Why was a check skipped? | `lyncea diagnose` | Observations, triggers and missing data |
| How do I save evidence? | `lyncea diagnose --output report.md --export report.zip` | Reports are written only on request. |

Live refresh needs an interactive Linux terminal. Press Ctrl+C to exit. The refresh interval defaults to 2s and accepts 500ms to 1m. The first frame and one-shot diagnosis use a roughly 250ms baseline. Sampling is sequential and can take longer than requested. Use `--once` for a frame without screen-height clipping. Redirection, pipes and TERM=dumb produce one plain frame. Set NO_COLOR to disable colors. Use `top --format json` or `top --format markdown` for one full report. Panels affect text only.

## Reading the numbers

- CPU usage uses total tick deltas. Idle includes I/O wait. Load is the kernel's 1, 5 and 15 minute average. PSI is the 10 second some average. Used RAM is total minus available.
- Up to 500 processes are sampled. Only the top 20 and their short names are included. THR means threads. FD means open descriptors. Missing permissions, vanished processes and counts over 4096 produce a dash. New or reused PIDs have no comparable CPU baseline. A truncated scan cannot exclude zombies outside the sample.
- Filesystem usage is used blocks divided by used plus available blocks. The view covers root and up to 16 additional supported local mounts. Rates use sector deltas for up to 64 whole devices. The overview shows the busiest device. Layered block devices may count the same traffic.
- NET ALL combines visible interfaces including loopback. The drop ratio uses delta drops divided by delta packets plus delta drops. TCP uses retransmitted over outgoing segment deltas. CurrEstab includes CLOSE_WAIT. Small samples fluctuate. Reset counters and empty denominators cannot establish a rate. Replay labels ratios from older snapshots as cumulative.
- DNS counts configured resolvers. To enable a lookup, run `lyncea diagnose --dns-target HOSTNAME`. This may access the network. The route check covers only the visible IPv4 default route.
- A passing check means its condition did not fire. Review several intervals and check for missing data.

## Privacy

Live mode keeps no history. Local reports can include identifying host and process details. File exports are written privately in the destination directory and replace the target after a successful write. Review all data before sharing.
