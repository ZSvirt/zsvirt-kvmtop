//go:build arm64

package types

// Arm64Stats matches KVM vcpu_stat fields on aarch64.
type Arm64Stats struct {
	HvcExitStat                uint64
	DeltaHvcExitStat           uint64
	WfeExitStat                uint64
	DeltaWfeExitStat           uint64
	WfiExitStat                uint64
	DeltaWfiExitStat           uint64
	MMIOExitUser               uint64
	DeltaMMIOExitUser          uint64
	MMIOExitKernel             uint64
	DeltaMMIOExitKernel        uint64
	SignalExits                uint64
	DeltaSignalExits           uint64
	Exits                      uint64
	DeltaExits                 uint64
	FPAsimdExitStat            uint64
	DeltaFPAsimdExitStat       uint64
	IrqExitStat                uint64
	DeltaIrqExitStat           uint64
	Sys64ExitStat              uint64
	DeltaSys64ExitStat         uint64
	MabtExitStat               uint64
	DeltaMabtExitStat          uint64
	FailEntryExitStat          uint64
	DeltaFailEntryExitStat     uint64
	InternalErrorExitStat      uint64
	DeltaInternalErrorExitStat uint64
	UnknownECExitStat          uint64
	DeltaUnknownECExitStat     uint64
	CP1532ExitStat             uint64
	DeltaCP1532ExitStat        uint64
	CP1564ExitStat             uint64
	DeltaCP1564ExitStat        uint64
	CP14MRExitStat             uint64
	DeltaCP14MRExitStat        uint64
	CP14LSExitStat             uint64
	DeltaCP14LSExitStat        uint64
	CP1464ExitStat             uint64
	DeltaCP1464ExitStat        uint64
	SMCExitStat                uint64
	DeltaSMCExitStat           uint64
	SVEExitStat                uint64
	DeltaSVEExitStat           uint64
	DebugExitStat              uint64
	DeltaDebugExitStat         uint64
}

// ArchStats is the aarch64 KVM exit counter set.
type ArchStats = Arm64Stats
