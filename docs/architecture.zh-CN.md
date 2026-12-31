# Lyncea 架构说明

## 定位

Lyncea 是面向 Linux 的本地优先故障诊断工具。它不替代长期监控平台，重点是故障现场采集、证据关联、可复现报告和离线 Replay。

## Phase 1 架构

```text
CLI
  |
  v
Linux sampler -> Collector Manager -> Snapshot -> Rules -> Report -> Terminal / Markdown / JSON / ZIP
                                       ^
                                       |
                                  Replay (ZIP)
```

### Core Engine

Core 使用 Go 编写，保持与 CLI、未来 Agent 和 Server 的数据模型兼容。Phase 1 使用一个 Go Module，通过包边界隔离模块，暂不拆分微服务或多个 Go Module。

### Collector

Linux 采集读取 `/proc`、`/sys`、statfs、解析器配置与 systemd 失败单元。每个采集器独立失败，失败状态会进入 Evidence，不能被当作正常状态。

### Rule

首期规则是内置 Go 规则。规则只读取 Evidence，不访问网络、不执行 Shell、不修改系统。后续可以使用 YAML 管理元数据，并在 Schema 稳定后增加受限 CEL 表达式。

### Report and Replay

报告包含 Schema、程序版本、规则版本、Snapshot、Evidence 引用和 Finding。ZIP 诊断包可在另一台机器上读取。Replay 只读取报告中的数据，不访问原始主机，也不执行系统命令。

## 后续架构

```text
React Web -> Go Server -> PostgreSQL
                  ^
                  |
             Go Agent -> Linux Host
```

Server、Agent、PostgreSQL、Web、AI、MCP 和 eBPF 都属于后续阶段。Agent 默认以宿主机原生二进制运行。Docker Compose 只用于自托管控制面。

## 隐私边界

公开仓库只允许合成数据。不得提交个人信息、内部主机、凭据、真实日志或生产报告。未来上传诊断包前必须支持脱敏预览和数据外发确认。

## 实时采样与重放

数据格式 1.1 增加可选窗口与进程排行。采样器保留上一帧读数，按实际时间差计算速率。实时界面、一次性报告和离线重放共享规则判断。旧格式 1.0 仅有累计比例时会保留累计标记。查看包读取原结论，重放使用当前程序内置规则。详见[使用说明](live.zh-CN.md)。
