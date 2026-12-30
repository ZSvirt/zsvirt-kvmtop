package proc

import (
	"fmt"
	"strconv"
	"strings"

	"zsvirt-kvmtop/internal/types"
	"zsvirt-kvmtop/internal/util"
)

// GetProcStat reads /proc/<pid>/stat or /proc/<ppid>/task/<pid>/stat.
func GetProcStat(dom *types.Domain) error {
	var path string
	if dom.Type == types.IsDomain {
		path = fmt.Sprintf("/proc/%d/stat", dom.PID)
	} else {
		path = fmt.Sprintf("/proc/%d/task/%d/stat", dom.PPID, dom.PID)
	}

	buf, err := util.ReadFile(path)
	if err != nil {
		return err
	}

	// comm is inside "(...)" and may contain spaces.
	open := strings.IndexByte(buf, '(')
	close := strings.LastIndexByte(buf, ')')
	if open < 0 || close <= open {
		return fmt.Errorf("invalid stat format for pid %d", dom.PID)
	}
	dom.VMName = buf[open+1 : close]

	rest := strings.Fields(buf[close+2:])
	if len(rest) < 39 {
		return fmt.Errorf("incomplete stat for pid %d", dom.PID)
	}

	dom.State = rest[0][0]
	dom.PPID, _ = strconv.Atoi(rest[1])
	dom.Pgrd, _ = strconv.Atoi(rest[2])
	dom.Flags, _ = strconv.ParseUint(rest[6], 10, 64)
	dom.MinFlt, _ = strconv.ParseUint(rest[7], 10, 64)
	dom.CMinFlt, _ = strconv.ParseUint(rest[8], 10, 64)
	dom.MajFlt, _ = strconv.ParseUint(rest[9], 10, 64)
	dom.CMajFlt, _ = strconv.ParseUint(rest[10], 10, 64)
	dom.UTime, _ = strconv.ParseUint(rest[11], 10, 64)
	dom.STime, _ = strconv.ParseUint(rest[12], 10, 64)
	dom.CUTime, _ = strconv.ParseUint(rest[13], 10, 64)
	dom.CSTime, _ = strconv.ParseUint(rest[14], 10, 64)
	dom.NLwp, _ = strconv.Atoi(rest[17])
	dom.Alarm, _ = strconv.ParseInt(rest[18], 10, 64)
	dom.StartTime, _ = strconv.ParseUint(rest[19], 10, 64)
	dom.VSize, _ = strconv.ParseUint(rest[20], 10, 64)
	dom.RSS, _ = strconv.ParseInt(rest[21], 10, 64)
	dom.RSSRlim, _ = strconv.ParseUint(rest[22], 10, 64)
	dom.Processor, _ = strconv.Atoi(rest[36])

	return nil
}

// RefreshDeltaStat updates utime/stime deltas.
func RefreshDeltaStat(newDom, oldDom *types.Domain) {
	newDom.DeltaUTime = util.CalcDelta(newDom.UTime, oldDom.UTime, oldDom.DeltaUTime)
	newDom.DeltaSTime = util.CalcDelta(newDom.STime, oldDom.STime, oldDom.DeltaSTime)
}
