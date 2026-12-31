package models

import (
	"encoding/json"
	"time"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

type EvidenceStatus string

const (
	EvidenceSuccess     EvidenceStatus = "success"
	EvidencePartial     EvidenceStatus = "partial"
	EvidenceUnavailable EvidenceStatus = "unavailable"
	EvidenceFailed      EvidenceStatus = "failed"
)

type FindingStatus string

const (
	FindingPass    FindingStatus = "pass"
	FindingFinding FindingStatus = "finding"
	FindingSkipped FindingStatus = "skipped"
	FindingError   FindingStatus = "error"
)

type Provenance struct {
	CollectorVersion string `json:"collector_version,omitempty"`
	Source           string `json:"source,omitempty"`
	Platform         string `json:"platform,omitempty"`
	PrivilegeLevel   string `json:"privilege_level,omitempty"`
	Redacted         bool   `json:"redacted"`
}

type Evidence struct {
	ID                 string          `json:"id"`
	Type               string          `json:"type"`
	Source             string          `json:"source"`
	ObservedAt         time.Time       `json:"observed_at"`
	CollectedAt        time.Time       `json:"collected_at"`
	SampleWindowMillis int64           `json:"sample_window_millis"`
	Status             EvidenceStatus  `json:"status"`
	Data               json.RawMessage `json:"data,omitempty"`
	Error              string          `json:"error,omitempty"`
	Provenance         Provenance      `json:"provenance"`
}

type CPUStats struct {
	Pressure        *float64 `json:"psi_some_avg10,omitempty"`
	LoadUnavailable bool     `json:"load_unavailable,omitempty"`
	UsagePercent    float64  `json:"usage_percent"`
	UserPercent     float64  `json:"user_percent"`
	SystemPercent   float64  `json:"system_percent"`
	IdlePercent     float64  `json:"idle_percent"`
	Load1           float64  `json:"load_1"`
	Load5           float64  `json:"load_5"`
	Load15          float64  `json:"load_15"`
	Cores           int      `json:"cores"`
}

type MemoryStats struct {
	Pressure        *float64 `json:"psi_some_avg10,omitempty"`
	SwapUnavailable bool     `json:"swap_unavailable,omitempty"`
	TotalBytes      uint64   `json:"total_bytes"`
	AvailableBytes  uint64   `json:"available_bytes"`
	UsedBytes       uint64   `json:"used_bytes"`
	UsedPercent     float64  `json:"used_percent"`
	SwapTotalBytes  uint64   `json:"swap_total_bytes"`
	SwapUsedBytes   uint64   `json:"swap_used_bytes"`
	SwapUsedPercent float64  `json:"swap_used_percent"`
}

type DiskRate struct {
	Device   string  `json:"device"`
	ReadBPS  float64 `json:"read_bytes_per_sec"`
	WriteBPS float64 `json:"write_bytes_per_sec"`
}
type FilesystemStats struct {
	Mounts            []FilesystemStats `json:"other_mounts,omitempty"`
	Devices           []DiskRate        `json:"io,omitempty"`
	Note              string            `json:"note,omitempty"`
	MountPoint        string            `json:"mount_point"`
	Filesystem        string            `json:"filesystem,omitempty"`
	TotalBytes        uint64            `json:"total_bytes"`
	UsedBytes         uint64            `json:"used_bytes"`
	AvailableBytes    uint64            `json:"available_bytes"`
	UsagePercent      float64           `json:"usage_percent"`
	InodeTotal        uint64            `json:"inode_total"`
	InodeUsed         uint64            `json:"inode_used"`
	InodeUsagePercent float64           `json:"inode_usage_percent"`
	ReadOnly          bool              `json:"read_only"`
}

type Process struct {
	PID     int      `json:"pid"`
	Name    string   `json:"name"`
	State   string   `json:"state"`
	CPU     *float64 `json:"cpu_percent"`
	RSS     uint64   `json:"rss_bytes"`
	Threads int      `json:"threads"`
	FD      *int     `json:"fd"`
}
type ProcessStats struct {
	Top          []Process `json:"top,omitempty"`
	Unreadable   int       `json:"unreadable"`
	ProcessCount int       `json:"process_count"`
	ZombieCount  int       `json:"zombie_count"`
	RSSBytes     uint64    `json:"rss_bytes"`
	Truncated    bool      `json:"truncated"`
}

type InterfaceRate struct {
	RX      float64 `json:"rx_bytes_per_sec"`
	TX      float64 `json:"tx_bytes_per_sec"`
	Packets uint64  `json:"packets_delta"`
	Drops   uint64  `json:"drops_delta"`
	Errors  uint64  `json:"errors_delta"`
}
type NetworkInterfaceStats struct {
	Rate      *InterfaceRate `json:"window,omitempty"`
	Name      string         `json:"name"`
	RXBytes   uint64         `json:"rx_bytes"`
	TXBytes   uint64         `json:"tx_bytes"`
	RXPackets uint64         `json:"rx_packets"`
	TXPackets uint64         `json:"tx_packets"`
	RXDropped uint64         `json:"rx_dropped"`
	TXDropped uint64         `json:"tx_dropped"`
	RXErrors  uint64         `json:"rx_errors"`
	TXErrors  uint64         `json:"tx_errors"`
}

type NetworkStats struct {
	Window     *InterfaceRate          `json:"window,omitempty"`
	Interfaces []NetworkInterfaceStats `json:"interfaces"`
	DropRatio  float64                 `json:"drop_ratio"`
	ErrorCount uint64                  `json:"error_count"`
}

type TCPWindow struct {
	Current int    `json:"-"`
	Retrans uint64 `json:"retrans_delta"`
	Out     uint64 `json:"out_delta"`
}
type TCPStats struct {
	Window                 *TCPWindow `json:"window,omitempty"`
	StatesAvailable        bool       `json:"states_available,omitempty"`
	Established            int        `json:"established"`
	TimeWait               int        `json:"time_wait"`
	RetransmissionSegments uint64     `json:"retransmission_segments"`
	OutSegments            uint64     `json:"out_segments"`
	RetransmissionRate     float64    `json:"retransmission_rate"`
}

type DNSStats struct {
	Count          int      `json:"nameserver_count,omitempty"`
	DurationMillis int64    `json:"duration_ms,omitempty"`
	Nameservers    []string `json:"nameservers"`
	Target         string   `json:"target"`
	Resolved       bool     `json:"resolved"`
	Error          string   `json:"error,omitempty"`
}

type RouteStats struct {
	DefaultRoute bool   `json:"default_route"`
	Interface    string `json:"interface,omitempty"`
	GatewayHex   string `json:"gateway_hex,omitempty"`
}

type SystemdStats struct {
	Count       int      `json:"failed_count,omitempty"`
	Available   bool     `json:"available"`
	FailedUnits []string `json:"failed_units,omitempty"`
}

type Snapshot struct {
	Kernel        string     `json:"kernel,omitempty"`
	UptimeSeconds int64      `json:"uptime_seconds,omitempty"`
	SchemaVersion string     `json:"schema_version"`
	CollectedAt   time.Time  `json:"collected_at"`
	Hostname      string     `json:"hostname"`
	OS            string     `json:"os"`
	Architecture  string     `json:"architecture"`
	Evidence      []Evidence `json:"evidence"`
}

type Finding struct {
	Observed        string        `json:"observed,omitempty"`
	Condition       string        `json:"condition,omitempty"`
	Basis           string        `json:"basis,omitempty"`
	Required        string        `json:"required_evidence,omitempty"`
	RuleID          string        `json:"rule_id"`
	RuleVersion     string        `json:"rule_version"`
	Category        string        `json:"category"`
	Severity        Severity      `json:"severity"`
	Status          FindingStatus `json:"status"`
	Title           string        `json:"title"`
	Description     string        `json:"description"`
	EvidenceIDs     []string      `json:"evidence_ids,omitempty"`
	Recommendations []string      `json:"recommendations,omitempty"`
	Confidence      string        `json:"confidence,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
	Error           string        `json:"error,omitempty"`
}

type Summary struct {
	CriticalFindings int `json:"critical_findings"`
	WarningFindings  int `json:"warning_findings"`
	InfoFindings     int `json:"info_findings"`
	SkippedRules     int `json:"skipped_rules"`
	FailedRules      int `json:"failed_rules"`
	FailedCollectors int `json:"failed_collectors"`
}

type Report struct {
	SchemaVersion  string    `json:"schema_version"`
	ToolVersion    string    `json:"tool_version"`
	RulesetVersion string    `json:"ruleset_version"`
	CreatedAt      time.Time `json:"created_at"`
	FinishedAt     time.Time `json:"finished_at"`
	Snapshot       Snapshot  `json:"snapshot"`
	Findings       []Finding `json:"findings"`
	Summary        Summary   `json:"summary"`
}
