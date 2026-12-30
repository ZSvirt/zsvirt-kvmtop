//go:build arm64

package field

import "zsvirt-kvmtop/internal/types"

// NewRegistry returns aarch64 KVM exit columns matching the C version.
func NewRegistry() *Registry {
	a := func(get func(*types.Domain) uint64) func(*types.Domain) any {
		return func(d *types.Domain) any { return get(d) }
	}
	cols := []Column{
		{"DID", Display, 5, KindDID, nil},
		{"VM/task-name", Display, 14, KindString, nil},
		{"PID", Display, 8, KindInt, func(d *types.Domain) any { return d.PID }},
		{"%CPU", Display, 8, KindFloat1, nil},
		{"EXThvc", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaHvcExitStat })},
		{"EXTwfe", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaWfeExitStat })},
		{"EXTwfi", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaWfiExitStat })},
		{"EXTmmioU", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaMMIOExitUser })},
		{"EXTmmioK", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaMMIOExitKernel })},
		{"EXTfp", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaFPAsimdExitStat })},
		{"EXTirq", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaIrqExitStat })},
		{"EXTsys64", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaSys64ExitStat })},
		{"EXTmabt", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaMabtExitStat })},
		{"EXTsum", Display, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaExits })},
		{"EXTerr", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaInternalErrorExitStat })},
		{"EXTukn", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaUnknownECExitStat })},
		{"EXTcp153", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaCP1532ExitStat })},
		{"EXTcp156", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaCP1564ExitStat })},
		{"EXT14m", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaCP14MRExitStat })},
		{"EXT14l", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaCP14LSExitStat })},
		{"EXT146", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaCP1464ExitStat })},
		{"EXTsmc", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaSMCExitStat })},
		{"EXTsve", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaSVEExitStat })},
		{"EXTdbg", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaDebugExitStat })},
		{"EXTfail", Hidden, 10, KindUint, a(func(d *types.Domain) uint64 { return d.Stats.Arch.DeltaFailEntryExitStat })},
		{"S", Display, 5, KindChar, nil},
		{"P", Display, 5, KindInt, func(d *types.Domain) any { return d.Processor }},
		{"%ST", Display, 8, KindFloat1, nil},
		{"%GUE", Display, 8, KindFloat1, nil},
		{"%HYP", Display, 8, KindFloat1, nil},
		{"WAITmax", Hidden, 9, KindFloat3, func(d *types.Domain) any { return float64(d.StMax) / 1e6 }},
	}
	return &Registry{Columns: append(cols, nodeColumns()...)}
}
