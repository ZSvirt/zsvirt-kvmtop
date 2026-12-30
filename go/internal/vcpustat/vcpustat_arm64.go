//go:build arm64

package vcpustat

import (
	"fmt"

	"zsvirt-kvmtop/internal/types"
	"zsvirt-kvmtop/internal/util"
)

func archFieldCount() int { return 28 }

func parseArchFields(dom *types.Domain, fields []string) error {
	a := &dom.Stats.Arch
	vals := []struct {
		dst *uint64
	}{
		{&a.HvcExitStat}, {&a.WfeExitStat}, {&a.WfiExitStat},
		{&a.MMIOExitUser}, {&a.MMIOExitKernel}, {&a.SignalExits}, {&a.Exits},
		{&a.FPAsimdExitStat}, {&a.IrqExitStat}, {&a.Sys64ExitStat}, {&a.MabtExitStat},
		{&a.FailEntryExitStat}, {&a.InternalErrorExitStat}, {&a.UnknownECExitStat},
		{&a.CP1532ExitStat}, {&a.CP1564ExitStat}, {&a.CP14MRExitStat},
		{&a.CP14LSExitStat}, {&a.CP1464ExitStat}, {&a.SMCExitStat},
		{&a.SVEExitStat}, {&a.DebugExitStat},
	}
	if len(fields) < len(vals)+5 {
		return fmt.Errorf("invalid aarch64 vcpu_stat field count")
	}
	for i := range vals {
		v, err := parseUint64(fields[i])
		if err != nil {
			return err
		}
		*vals[i].dst = v
	}
	tail := fields[len(vals):]
	dom.Stats.Steal, _ = parseUint64(tail[0])
	dom.Stats.StMax, _ = parseUint64(tail[1])
	dom.Stats.VCPUUTime, _ = parseUint64(tail[2])
	dom.Stats.VCPUSTime, _ = parseUint64(tail[3])
	dom.Stats.GTime, _ = parseUint64(tail[4])
	return nil
}

func refreshArchDelta(newStats, oldStats *types.VCPUStats) {
	na, oa := &newStats.Arch, &oldStats.Arch
	na.DeltaHvcExitStat = util.CalcDelta(na.HvcExitStat, oa.HvcExitStat, oa.DeltaHvcExitStat)
	na.DeltaWfeExitStat = util.CalcDelta(na.WfeExitStat, oa.WfeExitStat, oa.DeltaWfeExitStat)
	na.DeltaWfiExitStat = util.CalcDelta(na.WfiExitStat, oa.WfiExitStat, oa.DeltaWfiExitStat)
	na.DeltaMMIOExitUser = util.CalcDelta(na.MMIOExitUser, oa.MMIOExitUser, oa.DeltaMMIOExitUser)
	na.DeltaMMIOExitKernel = util.CalcDelta(na.MMIOExitKernel, oa.MMIOExitKernel, oa.DeltaMMIOExitKernel)
	na.DeltaSignalExits = util.CalcDelta(na.SignalExits, oa.SignalExits, oa.DeltaSignalExits)
	na.DeltaExits = util.CalcDelta(na.Exits, oa.Exits, oa.DeltaExits)
	na.DeltaFPAsimdExitStat = util.CalcDelta(na.FPAsimdExitStat, oa.FPAsimdExitStat, oa.DeltaFPAsimdExitStat)
	na.DeltaIrqExitStat = util.CalcDelta(na.IrqExitStat, oa.IrqExitStat, oa.DeltaIrqExitStat)
	na.DeltaSys64ExitStat = util.CalcDelta(na.Sys64ExitStat, oa.Sys64ExitStat, oa.DeltaSys64ExitStat)
	na.DeltaMabtExitStat = util.CalcDelta(na.MabtExitStat, oa.MabtExitStat, oa.DeltaMabtExitStat)
	na.DeltaFailEntryExitStat = util.CalcDelta(na.FailEntryExitStat, oa.FailEntryExitStat, oa.DeltaFailEntryExitStat)
	na.DeltaInternalErrorExitStat = util.CalcDelta(na.InternalErrorExitStat, oa.InternalErrorExitStat, oa.DeltaInternalErrorExitStat)
	na.DeltaUnknownECExitStat = util.CalcDelta(na.UnknownECExitStat, oa.UnknownECExitStat, oa.DeltaUnknownECExitStat)
	na.DeltaCP1532ExitStat = util.CalcDelta(na.CP1532ExitStat, oa.CP1532ExitStat, oa.DeltaCP1532ExitStat)
	na.DeltaCP1564ExitStat = util.CalcDelta(na.CP1564ExitStat, oa.CP1564ExitStat, oa.DeltaCP1564ExitStat)
	na.DeltaCP14MRExitStat = util.CalcDelta(na.CP14MRExitStat, oa.CP14MRExitStat, oa.DeltaCP14MRExitStat)
	na.DeltaCP14LSExitStat = util.CalcDelta(na.CP14LSExitStat, oa.CP14LSExitStat, oa.DeltaCP14LSExitStat)
	na.DeltaCP1464ExitStat = util.CalcDelta(na.CP1464ExitStat, oa.CP1464ExitStat, oa.DeltaCP1464ExitStat)
	na.DeltaSMCExitStat = util.CalcDelta(na.SMCExitStat, oa.SMCExitStat, oa.DeltaSMCExitStat)
	na.DeltaSVEExitStat = util.CalcDelta(na.SVEExitStat, oa.SVEExitStat, oa.DeltaSVEExitStat)
	na.DeltaDebugExitStat = util.CalcDelta(na.DebugExitStat, oa.DebugExitStat, oa.DeltaDebugExitStat)
}

func sumArch(dom, thread *types.Domain) {
	da, ta := &dom.Stats.Arch, &thread.Stats.Arch
	da.DeltaHvcExitStat += ta.DeltaHvcExitStat
	da.DeltaWfeExitStat += ta.DeltaWfeExitStat
	da.DeltaWfiExitStat += ta.DeltaWfiExitStat
	da.DeltaMMIOExitUser += ta.DeltaMMIOExitUser
	da.DeltaMMIOExitKernel += ta.DeltaMMIOExitKernel
	da.DeltaSignalExits += ta.DeltaSignalExits
	da.DeltaExits += ta.DeltaExits
	da.DeltaFPAsimdExitStat += ta.DeltaFPAsimdExitStat
	da.DeltaIrqExitStat += ta.DeltaIrqExitStat
	da.DeltaSys64ExitStat += ta.DeltaSys64ExitStat
	da.DeltaMabtExitStat += ta.DeltaMabtExitStat
	da.DeltaFailEntryExitStat += ta.DeltaFailEntryExitStat
	da.DeltaInternalErrorExitStat += ta.DeltaInternalErrorExitStat
	da.DeltaUnknownECExitStat += ta.DeltaUnknownECExitStat
	da.DeltaCP1532ExitStat += ta.DeltaCP1532ExitStat
	da.DeltaCP1564ExitStat += ta.DeltaCP1564ExitStat
	da.DeltaCP14MRExitStat += ta.DeltaCP14MRExitStat
	da.DeltaCP14LSExitStat += ta.DeltaCP14LSExitStat
	da.DeltaCP1464ExitStat += ta.DeltaCP1464ExitStat
	da.DeltaSMCExitStat += ta.DeltaSMCExitStat
	da.DeltaSVEExitStat += ta.DeltaSVEExitStat
	da.DeltaDebugExitStat += ta.DeltaDebugExitStat
}
