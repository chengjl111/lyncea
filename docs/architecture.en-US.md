# Lyncea Architecture

## Positioning

Lyncea is a local-first Linux troubleshooting toolkit. It complements long-term monitoring platforms by focusing on incident evidence collection, evidence correlation, reproducible reports, and offline replay.

## Phase 1 architecture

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

The Core is written in Go and keeps its data contracts compatible with future CLI, Agent, and Server processes. Phase 1 uses one Go module with package boundaries. It does not introduce microservices or multiple Go modules.

### Collectors

Linux collectors read `/proc`, `/sys`, statfs, resolver configuration and systemd failed units. Each collector fails independently. A failed collector is represented as Evidence with a failure status and is never interpreted as a healthy result.

### Rules

Phase 1 uses built-in Go rules. Rules only read Evidence. They do not access the network, execute shell commands, or modify the system. YAML metadata and constrained CEL expressions may be added after the schema is stable.

### Reports and replay

A report records its schema, program version, ruleset version, Snapshot, Evidence references, and Findings. A ZIP diagnostic package can be inspected on another machine. Replay reads only the package and never accesses the original host or runs system commands.

## Later architecture

```text
React Web -> Go Server -> PostgreSQL
                  ^
                  |
             Go Agent -> Linux Host
```

Server, Agent, PostgreSQL, Web, AI, MCP, and eBPF are later phases. The Agent will default to a native host binary. Docker Compose is for the self-hosted control plane.

## Privacy boundary

Only synthetic data belongs in the public repository. Do not commit personal information, internal hosts, credentials, real logs, or production reports. Future report uploads must provide sanitization preview and explicit data-egress consent.

## Sampling and replay

Schema 1.1 adds optional window measurements and ranked processes. The sampler retains the previous readings and uses elapsed time for rates. Live and one-shot views and replay share the rule engine. Legacy 1.0 ratios are labeled cumulative. Inspection reads stored decisions, while replay applies the current built-ins. See the [guide](live.en-US.md).
