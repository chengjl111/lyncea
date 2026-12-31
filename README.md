# Lyncea

[![CI](https://github.com/chengjl111/lyncea/actions/workflows/ci.yml/badge.svg)](https://github.com/chengjl111/lyncea/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/chengjl111/lyncea)](https://github.com/chengjl111/lyncea/releases/latest) [![License](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)

**Live Linux diagnostics in your terminal.** [简体中文](README.zh-CN.md)

Start with `lyncea top` to see the busiest processes, memory pressure and network activity. Run `lyncea diagnose` to compare the readings with 11 built-in checks. Save a snapshot only when you need one. Lyncea runs locally as a single binary without an agent, database or account.

```text
LYNCEA   LIVE   14:06:22   ALL   demo
Critical 0   Warning 1   Skipped 2   Errors 0   Gaps 0
WARNING  High CPU usage   92.00% busy
linux/amd64  6.8.0   up 2d 05h21m   window 2s
CPU      92.0% busy    user 84.0%   sys 8.0%   idle 8.0%   4 CPUs
LOAD     1/5/15m   3.72   2.38   1.14       CPU PSI 10s  2.31%
RAM      42.5% used   3.4GiB / 8.0GiB   available 4.6GiB
SWAP     off                                RAM PSI 10s  0.00%
DISK     / rw   58.0% used   29.0GiB / 50.0GiB   inode 7.1%
IO       vda          read 2.0MiB/s   write 512.0KiB/s
NET ALL  RX 1.1MiB/s    TX 86.0KiB/s   drops +0  errors +0
TCP      CurrEstab 46   TW 9   retrans 1/1804  0.06%
DNS      resolvers 2, probe off   IPv4 default via eth0
SYSTEMD  0 failed units
-------------------------------------------------------------------------------
PROCESS  148 sampled   0 zombies
     PID     CPU%         RSS   THR     FD   S   NAME
    1234    340.0    612.0MiB     8     34   R   worker
```

*Illustrative data, abbreviated. Process CPU uses one core as 100%.*

## Install on Linux

```sh
curl -fsSL https://raw.githubusercontent.com/chengjl111/lyncea/v0.2.0/scripts/install.sh | sh -s -- --version v0.2.0
```

The installer selects amd64 or arm64, checks the archive against the release SHA-256 list and installs to `~/.local/bin` for a regular user or `/usr/local/bin` for root. If your shell cannot find the command, run `~/.local/bin/lyncea top`. Review the [installer](https://github.com/chengjl111/lyncea/blob/v0.2.0/scripts/install.sh) or download the [archive and checksums](https://github.com/chengjl111/lyncea/releases/tag/v0.2.0) directly.

## Watch a host

```sh
lyncea top
lyncea top --panel process --interval 1s
lyncea top --panel network
lyncea top --panel disk
lyncea top --panel services
lyncea top --once
```

Refresh defaults to two seconds. Press Ctrl+C to return to your shell. Piping the output produces a single plain frame. A dash or `n/a` means a measurement was unavailable. [Read the metrics guide](docs/live.en-US.md).

## Inspect a decision

```sh
lyncea diagnose
lyncea diagnose --format json --output report.json
lyncea diagnose --output report.md --export report.zip
lyncea report inspect report.zip
lyncea replay report.zip
```

The report links each decision to its observed value, trigger and evidence. A passing check covers only the sampled condition. Skipped checks explain what could not be evaluated. Inspection displays stored decisions. Replay applies the installed rules to the recorded evidence offline.

**Privacy.** DNS lookups require `diagnose --dns-target HOSTNAME`. By default Lyncea reads local resolver configuration. Reports can include hostnames, mount paths, short process names and failed units. Review them before sharing. Never attach a raw production report to an issue.

## Build from source

Use Go 1.24 or newer. The included fixture is synthetic.

```sh
go build -trimpath -o lyncea ./cmd/lyncea
./lyncea diagnose --fixture tests/fixtures/abnormal.json
go test ./...
```

[Architecture](docs/architecture.en-US.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Apache 2.0](LICENSE)
