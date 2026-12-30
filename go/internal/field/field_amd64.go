//go:build !arm64

package field

import "zsvirt-kvmtop/internal/types"

// NewRegistry returns x86_64 KVM exit columns matching the C version.
func NewRegistry() *Registry {
	a := func(get func(*types.Domain) uint64) func(*types.Domain) any {
		return func(d *types.Domain) any { return get(d) }
	}
	cols := []Column{
		{"DID", Display, 5, KindDID, nil},
		{"VM/task-name", Display, 14, KindString, nil},
		{"PID", Display, 8, KindInt, func(d *types.Domain) any { return d.PID }},
		{"%CPU", Display, 8, KindFloat1, nil},
		{"PFfix", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaPFFixed })},
		{"PFgu", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaPFGuest })},
		{"INvlpg", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaInvlpg })},
		{"EXTio", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaIOExits })},
		{"EXTmmio", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaMMIOExits })},
		{"EXTsum", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaExits })},
		{"EXThalt", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaHaltExits })},
		{"EXTsig", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaSignalExits })},
		{"EXTirq", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaIrqExits })},
		{"EXTnmiW", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaNMIWindowExits })},
		{"EXTirqW", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaIrqWindowExits })},
		{"IrqIn", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaIrqInjections })},
		{"NmiIn", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaNMIInjections })},
		{"TLBfl", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaTLBFlush })},
		{"HostReL", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaHostStateReload })},
		{"Hyperv", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaHypercalls })},
		{"EXTcr", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaCrExits })},
		{"EXTrmsr", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaMsrRdExits })},
		{"EXTwmsr", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaMsrWrExits })},
		{"EXTapic", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaApicWrExits })},
		{"EXTeptv", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaEptVioExits })},
		{"EXTeptm", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaEptMisExits })},
		{"EXTpau", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaPauseExits })},
		{"S", Display, 5, KindChar, nil},
		{"P", Display, 5, KindInt, func(d *types.Domain) any { return d.Processor }},
		{"%ST", Display, 8, KindFloat1, nil},
		{"%GUE", Display, 8, KindFloat1, nil},
		{"%HYP", Display, 8, KindFloat1, nil},
		{"WAITmax", Hidden, 9, KindFloat3, func(d *types.Domain) any { return float64(d.StMax) / 1e6 }},
	}
	return &Registry{Columns: append(cols, nodeColumns()...)}
}
