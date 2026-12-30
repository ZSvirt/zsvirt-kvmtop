//go:build !arm64

package vcpustat

import (
	"fmt"

	"zsvirt-kvmtop/internal/types"
	"zsvirt-kvmtop/internal/util"
)

func archFieldCount() int { return 36 }

func parseArchFields(dom *types.Domain, fields []string) error {
	a := &dom.Stats.Arch
	vals := []struct {
		dst *uint64
	}{
		{&a.PFFixed}, {&a.PFGuest}, {&a.TLBFlush}, {&a.Invlpg}, {&a.Exits},
		{&a.IOExits}, {&a.MMIOExits}, {&a.SignalExits}, {&a.IrqWindowExits},
		{&a.NMIWindowExits}, {&a.HaltExits}, {&a.HaltSuccessfulPoll},
		{&a.HaltAttemptedPoll}, {&a.HaltWakeup}, {&a.RequestIrqExits},
		{&a.IrqExits}, {&a.HostStateReload}, {&a.FpuReload},
		{&a.InsnEmulation}, {&a.InsnEmulationFail}, {&a.Hypercalls},
		{&a.IrqInjections}, {&a.NMIInjections}, {&a.CrExits},
		{&a.MsrRdExits}, {&a.MsrWrExits}, {&a.ApicWrExits},
		{&a.EptVioExits}, {&a.EptMisExits}, {&a.PauseExits},
	}
	if len(fields) < len(vals)+5 {
		return fmt.Errorf("invalid amd64 vcpu_stat field count")
	}
	for i := range vals {
		v, err := parseUint64(fields[i])
		if err != nil {
			return err
		}
		*vals[i].dst = v
	}
	tail := fields[len(vals):]
	for i, dst := range []*uint64{&dom.Stats.Steal, &dom.Stats.StMax,
		&dom.Stats.VCPUUTime, &dom.Stats.VCPUSTime, &dom.Stats.GTime} {
		v, err := parseUint64(tail[i])
		if err != nil {
			return err
		}
		*dst = v
	}
	return nil
}

func refreshArchDelta(newStats, oldStats *types.VCPUStats) {
	na, oa := &newStats.Arch, &oldStats.Arch
	na.DeltaPFFixed = util.CalcDelta(na.PFFixed, oa.PFFixed, oa.DeltaPFFixed)
	na.DeltaPFGuest = util.CalcDelta(na.PFGuest, oa.PFGuest, oa.DeltaPFGuest)
	na.DeltaTLBFlush = util.CalcDelta(na.TLBFlush, oa.TLBFlush, oa.DeltaTLBFlush)
	na.DeltaInvlpg = util.CalcDelta(na.Invlpg, oa.Invlpg, oa.DeltaInvlpg)
	na.DeltaExits = util.CalcDelta(na.Exits, oa.Exits, oa.DeltaExits)
	na.DeltaIOExits = util.CalcDelta(na.IOExits, oa.IOExits, oa.DeltaIOExits)
	na.DeltaMMIOExits = util.CalcDelta(na.MMIOExits, oa.MMIOExits, oa.DeltaMMIOExits)
	na.DeltaSignalExits = util.CalcDelta(na.SignalExits, oa.SignalExits, oa.DeltaSignalExits)
	na.DeltaIrqWindowExits = util.CalcDelta(na.IrqWindowExits, oa.IrqWindowExits, oa.DeltaIrqWindowExits)
	na.DeltaNMIWindowExits = util.CalcDelta(na.NMIWindowExits, oa.NMIWindowExits, oa.DeltaNMIWindowExits)
	na.DeltaHaltExits = util.CalcDelta(na.HaltExits, oa.HaltExits, oa.DeltaHaltExits)
	na.DeltaHaltSuccessfulPoll = util.CalcDelta(na.HaltSuccessfulPoll, oa.HaltSuccessfulPoll, oa.DeltaHaltSuccessfulPoll)
	na.DeltaHaltAttemptedPoll = util.CalcDelta(na.HaltAttemptedPoll, oa.HaltAttemptedPoll, oa.DeltaHaltAttemptedPoll)
	na.DeltaHaltWakeup = util.CalcDelta(na.HaltWakeup, oa.HaltWakeup, oa.DeltaHaltWakeup)
	na.DeltaRequestIrqExits = util.CalcDelta(na.RequestIrqExits, oa.RequestIrqExits, oa.DeltaRequestIrqExits)
	na.DeltaIrqExits = util.CalcDelta(na.IrqExits, oa.IrqExits, oa.DeltaIrqExits)
	na.DeltaHostStateReload = util.CalcDelta(na.HostStateReload, oa.HostStateReload, oa.DeltaHostStateReload)
	na.DeltaFpuReload = util.CalcDelta(na.FpuReload, oa.FpuReload, oa.DeltaFpuReload)
	na.DeltaInsnEmulation = util.CalcDelta(na.InsnEmulation, oa.InsnEmulation, oa.DeltaInsnEmulation)
	na.DeltaInsnEmulationFail = util.CalcDelta(na.InsnEmulationFail, oa.InsnEmulationFail, oa.DeltaInsnEmulationFail)
	na.DeltaHypercalls = util.CalcDelta(na.Hypercalls, oa.Hypercalls, oa.DeltaHypercalls)
	na.DeltaIrqInjections = util.CalcDelta(na.IrqInjections, oa.IrqInjections, oa.DeltaIrqInjections)
	na.DeltaNMIInjections = util.CalcDelta(na.NMIInjections, oa.NMIInjections, oa.DeltaNMIInjections)
	na.DeltaCrExits = util.CalcDelta(na.CrExits, oa.CrExits, oa.DeltaCrExits)
	na.DeltaMsrRdExits = util.CalcDelta(na.MsrRdExits, oa.MsrRdExits, oa.DeltaMsrRdExits)
	na.DeltaMsrWrExits = util.CalcDelta(na.MsrWrExits, oa.MsrWrExits, oa.DeltaMsrWrExits)
	na.DeltaApicWrExits = util.CalcDelta(na.ApicWrExits, oa.ApicWrExits, oa.DeltaApicWrExits)
	na.DeltaEptVioExits = util.CalcDelta(na.EptVioExits, oa.EptVioExits, oa.DeltaEptVioExits)
	na.DeltaEptMisExits = util.CalcDelta(na.EptMisExits, oa.EptMisExits, oa.DeltaEptMisExits)
	na.DeltaPauseExits = util.CalcDelta(na.PauseExits, oa.PauseExits, oa.DeltaPauseExits)
}

func sumArch(dom, thread *types.Domain) {
	da, ta := &dom.Stats.Arch, &thread.Stats.Arch
	da.DeltaPFFixed += ta.DeltaPFFixed
	da.DeltaPFGuest += ta.DeltaPFGuest
	da.DeltaTLBFlush += ta.DeltaTLBFlush
	da.DeltaInvlpg += ta.DeltaInvlpg
	da.DeltaExits += ta.DeltaExits
	da.DeltaIOExits += ta.DeltaIOExits
	da.DeltaMMIOExits += ta.DeltaMMIOExits
	da.DeltaSignalExits += ta.DeltaSignalExits
	da.DeltaIrqWindowExits += ta.DeltaIrqWindowExits
	da.DeltaNMIWindowExits += ta.DeltaNMIWindowExits
	da.DeltaHaltExits += ta.DeltaHaltExits
	da.DeltaHaltSuccessfulPoll += ta.DeltaHaltSuccessfulPoll
	da.DeltaHaltAttemptedPoll += ta.DeltaHaltAttemptedPoll
	da.DeltaHaltWakeup += ta.DeltaHaltWakeup
	da.DeltaRequestIrqExits += ta.DeltaRequestIrqExits
	da.DeltaIrqExits += ta.DeltaIrqExits
	da.DeltaHostStateReload += ta.DeltaHostStateReload
	da.DeltaFpuReload += ta.DeltaFpuReload
	da.DeltaInsnEmulation += ta.DeltaInsnEmulation
	da.DeltaInsnEmulationFail += ta.DeltaInsnEmulationFail
	da.DeltaHypercalls += ta.DeltaHypercalls
	da.DeltaIrqInjections += ta.DeltaIrqInjections
	da.DeltaNMIInjections += ta.DeltaNMIInjections
	da.DeltaCrExits += ta.DeltaCrExits
	da.DeltaMsrRdExits += ta.DeltaMsrRdExits
	da.DeltaMsrWrExits += ta.DeltaMsrWrExits
	da.DeltaApicWrExits += ta.DeltaApicWrExits
	da.DeltaEptVioExits += ta.DeltaEptVioExits
	da.DeltaEptMisExits += ta.DeltaEptMisExits
	da.DeltaPauseExits += ta.DeltaPauseExits
}
