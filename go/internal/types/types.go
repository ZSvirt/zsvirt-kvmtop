package types

import "time"

const (
	DomainNameMax = 256
	BufSize       = 1024
	MaxVCPUNum    = 1024
	MaxNodeNum    = 16

	IsDomain = iota
	IsVCPU
	IsThread
)

// Domain mirrors the C struct domain for proc and scheduling fields.
type Domain struct {
	SampleSeconds float64
	Type          int
	DomainID      int
	VMName        string
	PID           int
	State         byte
	PPID          int
	Pgrd          int
	NLwp          int
	Processor     int
	Alarm         int64
	RSS           int64
	Flags         uint64
	MinFlt        uint64
	CMinFlt       uint64
	MajFlt        uint64
	CMajFlt       uint64
	VSize         uint64
	RSSRlim       uint64
	UTime         uint64
	DeltaUTime    uint64
	STime         uint64
	DeltaSTime    uint64
	CUTime        uint64
	CSTime        uint64
	StartTime     uint64

	Stats            VCPUStats
	Delta            VCPUStats
	StMax            uint64
	SMPVCPUs         int
	BandwidthUpdated bool
	CtlBandwidth     [MaxNodeNum]int64
	Threads          []*Domain
}

// DomainList holds all running domains and host-level resctrl data.
type DomainList struct {
	SampledAt time.Time
	Domains   []*Domain
	NodeNum   int
	Bandwidth [MaxNodeNum]int64
}

// VCPUStats holds KVM vcpu_stat counters; arch-specific fields use build tags.
type VCPUStats struct {
	PID uint32

	// common tail fields (always present after arch-specific block)
	Steal          uint64
	DeltaSteal     uint64
	StMax          uint64
	VCPUUTime      uint64
	DeltaVCPUUTime uint64
	VCPUSTime      uint64
	DeltaVCPUSTime uint64
	GTime          uint64
	DeltaGTime     uint64

	Arch ArchStats
}
