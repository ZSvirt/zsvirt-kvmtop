//go:build !arm64

package types

// Amd64Stats matches KVM vcpu_stat fields on x86_64.
type Amd64Stats struct {
	PFFixed                 uint64
	DeltaPFFixed            uint64
	PFGuest                 uint64
	DeltaPFGuest            uint64
	TLBFlush                uint64
	DeltaTLBFlush           uint64
	Invlpg                  uint64
	DeltaInvlpg             uint64
	Exits                   uint64
	DeltaExits              uint64
	IOExits                 uint64
	DeltaIOExits            uint64
	MMIOExits               uint64
	DeltaMMIOExits          uint64
	SignalExits             uint64
	DeltaSignalExits        uint64
	IrqWindowExits          uint64
	DeltaIrqWindowExits     uint64
	NMIWindowExits          uint64
	DeltaNMIWindowExits     uint64
	HaltExits               uint64
	DeltaHaltExits          uint64
	HaltSuccessfulPoll      uint64
	DeltaHaltSuccessfulPoll uint64
	HaltAttemptedPoll       uint64
	DeltaHaltAttemptedPoll  uint64
	HaltWakeup              uint64
	DeltaHaltWakeup         uint64
	RequestIrqExits         uint64
	DeltaRequestIrqExits    uint64
	IrqExits                uint64
	DeltaIrqExits           uint64
	HostStateReload         uint64
	DeltaHostStateReload    uint64
	FpuReload               uint64
	DeltaFpuReload          uint64
	InsnEmulation           uint64
	DeltaInsnEmulation      uint64
	InsnEmulationFail       uint64
	DeltaInsnEmulationFail  uint64
	Hypercalls              uint64
	DeltaHypercalls         uint64
	IrqInjections           uint64
	DeltaIrqInjections      uint64
	NMIInjections           uint64
	DeltaNMIInjections      uint64
	CrExits                 uint64
	DeltaCrExits            uint64
	MsrRdExits              uint64
	DeltaMsrRdExits         uint64
	MsrWrExits              uint64
	DeltaMsrWrExits         uint64
	ApicWrExits             uint64
	DeltaApicWrExits        uint64
	EptVioExits             uint64
	DeltaEptVioExits        uint64
	EptMisExits             uint64
	DeltaEptMisExits        uint64
	PauseExits              uint64
	DeltaPauseExits         uint64
}

// ArchStats is the x86_64 KVM exit counter set.
type ArchStats = Amd64Stats
