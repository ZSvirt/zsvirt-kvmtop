package vcpustat

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"zsvirt-kvmtop/internal/types"
	"zsvirt-kvmtop/internal/util"
)

const kvmVCPUStatPath = "/sys/kernel/debug/kvm/vcpu_stat"

// GetVCPUList reads all vcpu_stat lines from debugfs.
func GetVCPUList() ([]*types.Domain, error) {
	f, err := os.Open(kvmVCPUStatPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readVCPUList(f)
}

func readVCPUList(f io.Reader) ([]*types.Domain, error) {

	var list []*types.Domain
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		dom := &types.Domain{Type: types.IsVCPU}
		if err := parseVCPUStatLine(scanner.Text(), dom); err != nil {
			return nil, fmt.Errorf("parse %s: %w", kvmVCPUStatPath, err)
		}
		list = append(list, dom)
	}
	return list, scanner.Err()
}

// AttachVCPUStat copies vcpu_stat counters into a thread by pid match.
func AttachVCPUStat(dom *types.Domain, vcpuList []*types.Domain) bool {
	for _, vcpu := range vcpuList {
		if int(vcpu.Stats.PID) == dom.PID {
			copyStats(&dom.Stats, &vcpu.Stats)
			return true
		}
	}
	return false
}

// RefreshDeltaVCPUStat updates all vcpu_stat deltas.
func RefreshDeltaVCPUStat(newDom, oldDom *types.Domain) {
	refreshCommonDelta(&newDom.Stats, &oldDom.Stats)
	refreshArchDelta(&newDom.Stats, &oldDom.Stats)
}

// SumVCPUStat aggregates thread vcpu_stat deltas into domain totals.
func SumVCPUStat(dom, thread *types.Domain) {
	sumCommon(dom, thread)
	sumArch(dom, thread)
	dom.StMax += thread.Stats.StMax
}

func parseUint64(s string) (uint64, error) {
	return strconv.ParseUint(strings.TrimSpace(s), 10, 64)
}

func parseUint32(s string) (uint32, error) {
	v, err := strconv.ParseUint(strings.TrimSpace(s), 10, 32)
	return uint32(v), err
}

func refreshCommonDelta(newStats, oldStats *types.VCPUStats) {
	newStats.DeltaSteal = util.CalcDelta(newStats.Steal, oldStats.Steal, oldStats.DeltaSteal)
	newStats.DeltaVCPUUTime = util.CalcDelta(newStats.VCPUUTime, oldStats.VCPUUTime, oldStats.DeltaVCPUUTime)
	newStats.DeltaVCPUSTime = util.CalcDelta(newStats.VCPUSTime, oldStats.VCPUSTime, oldStats.DeltaVCPUSTime)
	newStats.DeltaGTime = util.CalcDelta(newStats.GTime, oldStats.GTime, oldStats.DeltaGTime)
}

func sumCommon(dom, thread *types.Domain) {
	dom.Stats.DeltaSteal += thread.Stats.DeltaSteal
	dom.Stats.DeltaVCPUUTime += thread.Stats.DeltaVCPUUTime
	dom.Stats.DeltaVCPUSTime += thread.Stats.DeltaVCPUSTime
	dom.Stats.DeltaGTime += thread.Stats.DeltaGTime
}

func copyStats(dst, src *types.VCPUStats) {
	*dst = *src
}

func parseVCPUStatLine(line string, dom *types.Domain) error {
	fields := strings.Fields(line)
	expected := archFieldCount()
	if len(fields) < expected {
		return fmt.Errorf("short vcpu_stat line: got %d want %d", len(fields), expected)
	}

	pid, err := parseUint32(fields[0])
	if err != nil {
		return err
	}
	dom.Stats.PID = pid
	return parseArchFields(dom, fields[1:])
}
