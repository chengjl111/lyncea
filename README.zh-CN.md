# Lyncea

[![CI](https://github.com/chengjl111/lyncea/actions/workflows/ci.yml/badge.svg)](https://github.com/chengjl111/lyncea/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/chengjl111/lyncea)](https://github.com/chengjl111/lyncea/releases/latest) [![License](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)

**直接在终端排查 Linux 故障。** [English](README.md)

运行 `lyncea top` 查看进程排行、内存压力、磁盘读写与网卡收发。用 `lyncea diagnose` 对照 11 条规则的实测值和阈值。整个工具只有一个二进制文件，无需账号、常驻服务或数据库。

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

*以上为截取的合成示例。进程 CPU 以单核为 100%，多线程进程可超过 100%。*

## 在 Linux 上安装

```sh
curl -fsSL https://raw.githubusercontent.com/chengjl111/lyncea/v0.2.0/scripts/install.sh | sh -s -- --version v0.2.0
```

安装器会自动选择 amd64 或 arm64，并按发布清单校验压缩包的 SHA-256。普通用户默认安装到 `~/.local/bin`，root 默认安装到 `/usr/local/bin`。如果命令不在 PATH 里，直接运行 `~/.local/bin/lyncea top`。也可以先[查看安装脚本](https://github.com/chengjl111/lyncea/blob/v0.2.0/scripts/install.sh)，或[手动下载发布包和校验清单](https://github.com/chengjl111/lyncea/releases/tag/v0.2.0)。

## 实时查看

```sh
lyncea top
lyncea top --panel process --interval 1s
lyncea top --panel network
lyncea top --panel disk
lyncea top --panel services
lyncea top --once
```

默认每两秒刷新。按 Ctrl+C 恢复原终端。通过管道输出时自动切换为单帧纯文本。短横线或 `n/a` 表示缺少有效读数。详见[指标说明](docs/live.zh-CN.md)。

## 核对诊断依据

```sh
lyncea diagnose
lyncea diagnose --format json --output report.json
lyncea diagnose --output report.md --export report.zip
lyncea report inspect report.zip
lyncea replay report.zip
```

报告列出实测值、触发条件和证据来源。通过只代表本次采样未触发对应条件。跳过的检查会说明原因。查看诊断包可读取当时的结论，离线重放则使用当前安装的规则重新分析现场数据。

**隐私提醒。** 默认仅读取本地解析配置。主动查询需显式指定 `diagnose --dns-target HOSTNAME`。报告可能包含主机名、挂载路径、进程短名称和失败单元名。分享前请审阅，切勿向公开 Issue 上传生产环境原始报告。

## 源码构建

使用 Go 1.24 或更高版本。随附的异常样本完全由合成数据构成。

```sh
go build -trimpath -o lyncea ./cmd/lyncea
./lyncea diagnose --fixture tests/fixtures/abnormal.json
go test ./...
```

[架构](docs/architecture.zh-CN.md) · [贡献指南](CONTRIBUTING.md) · [安全策略](SECURITY.md) · [Apache 2.0](LICENSE)
