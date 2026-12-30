package domain

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"zsvirt-kvmtop/internal/proc"
	"zsvirt-kvmtop/internal/types"
	"zsvirt-kvmtop/internal/util"
	"zsvirt-kvmtop/internal/vcpustat"
)

const varRunQEMUPath = "/var/run/libvirt/qemu"

// Manager discovers QEMU domains and refreshes metrics.
type Manager struct {
	MonitorID int
}

// Refresh rebuilds domain list and computes deltas against previous snapshot.
func (m *Manager) Refresh(now, prev *types.DomainList) error {
	*prev = *now
	prev.Domains = now.Domains

	now.SampledAt = time.Now()
	now.NodeNum = 0
	now.Domains = nil
	for i := range now.Bandwidth {
		now.Bandwidth[i] = 0
	}

	vcpuList, err := vcpustat.GetVCPUList()
	if err != nil {
		return err
	}

	domains, err := m.discoverDomains(vcpuList)
	if err != nil {
		return err
	}
	now.Domains = domains

	oldByID := make(map[int]*types.Domain, len(prev.Domains))
	for _, d := range prev.Domains {
		oldByID[d.DomainID] = d
	}

	for _, dom := range now.Domains {
		if !prev.SampledAt.IsZero() {
			dom.SampleSeconds = now.SampledAt.Sub(prev.SampledAt).Seconds()
		}
		for _, thread := range dom.Threads {
			thread.SampleSeconds = dom.SampleSeconds
		}
		old := oldByID[dom.DomainID]
		if old == nil || old.PID != dom.PID || old.StartTime != dom.StartTime {
			continue
		}
		proc.RefreshDeltaStat(dom, old)
		refreshThreads(dom, old)
	}
	return nil
}

func (m *Manager) discoverDomains(vcpuList []*types.Domain) ([]*types.Domain, error) {
	entries, err := os.ReadDir(varRunQEMUPath)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var domains []*types.Domain
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".pid") {
			continue
		}
		dom, err := m.loadDomain(ent.Name(), vcpuList)
		if err != nil {
			continue
		}
		domains = append(domains, dom)
	}
	return domains, nil
}

func (m *Manager) loadDomain(pidFile string, vcpuList []*types.Domain) (*types.Domain, error) {
	path := filepath.Join(varRunQEMUPath, pidFile)
	pidStr, err := util.ReadFile(path)
	if err != nil {
		return nil, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(pidStr))
	if err != nil || pid < 1 {
		return nil, fmt.Errorf("invalid pid in %s", pidFile)
	}

	dom := &types.Domain{
		Type: types.IsDomain,
		PID:  pid,
	}
	dom.DomainID = idFromCgroup(pid)
	if dom.DomainID < 0 {
		return nil, fmt.Errorf("domain id not found for pid %d", pid)
	}
	if m.MonitorID >= 0 && dom.DomainID != m.MonitorID {
		return nil, fmt.Errorf("filtered domain %d", dom.DomainID)
	}
	if err := proc.GetProcStat(dom); err != nil {
		return nil, err
	}
	if err := loadThreads(dom, vcpuList); err != nil {
		return nil, err
	}

	name := strings.TrimSuffix(pidFile, ".pid")
	if len(name) >= types.DomainNameMax {
		return nil, fmt.Errorf("vm name too long")
	}
	dom.VMName = name
	return dom, nil
}

func idFromCgroup(pid int) int {
	path := fmt.Sprintf("/proc/%d/cgroup", pid)
	data, err := util.ReadFile(path)
	if err != nil {
		return -1
	}
	return parseCgroupID(data)
}

func parseCgroupID(data string) int {
	for _, line := range strings.Split(data, "\n") {
		parts := strings.SplitN(line, ":", 3)
		if len(parts) != 3 {
			continue
		}
		if parts[1] != "" && !strings.Contains(","+parts[1]+",", ",cpuset,") {
			continue
		}
		idx := strings.Index(line, "machine-qemu\\x2d")
		if idx < 0 {
			continue
		}
		rest := line[idx+len("machine-qemu\\x2d"):]
		var digits strings.Builder
		for _, r := range rest {
			if r >= '0' && r <= '9' {
				digits.WriteRune(r)
			} else {
				break
			}
		}
		if digits.Len() == 0 {
			continue
		}
		id, err := strconv.Atoi(digits.String())
		if err == nil {
			return id
		}
	}
	return -1
}

func loadThreads(dom *types.Domain, vcpuList []*types.Domain) error {
	if dom.NLwp <= 0 {
		return fmt.Errorf("invalid nlwp for pid %d", dom.PID)
	}
	taskDir := fmt.Sprintf("/proc/%d/task", dom.PID)
	entries, err := os.ReadDir(taskDir)
	if err != nil {
		return err
	}

	dom.Threads = make([]*types.Domain, 0, dom.NLwp)
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		tid, err := strconv.Atoi(ent.Name())
		if err != nil || tid < 1 {
			continue
		}
		thread := &types.Domain{
			Type: types.IsThread,
			PID:  tid,
			PPID: dom.PID,
		}
		if err := proc.GetProcStat(thread); err != nil {
			continue
		}
		thread.SMPVCPUs = 1
		if vcpustat.AttachVCPUStat(thread, vcpuList) {
			thread.Type = types.IsVCPU
			thread.StMax = thread.Stats.StMax
			dom.SMPVCPUs++
		}
		dom.Threads = append(dom.Threads, thread)
	}
	return nil
}

func refreshThreads(dom, oldDom *types.Domain) {
	oldByPID := make(map[int]*types.Domain, len(oldDom.Threads))
	for _, t := range oldDom.Threads {
		oldByPID[t.PID] = t
	}
	for _, thread := range dom.Threads {
		old := oldByPID[thread.PID]
		if old == nil || old.StartTime != thread.StartTime || old.Type != thread.Type {
			continue
		}
		proc.RefreshDeltaStat(thread, old)
		if thread.Type == types.IsVCPU {
			vcpustat.RefreshDeltaVCPUStat(thread, old)
			vcpustat.SumVCPUStat(dom, thread)
		}
	}
}

// TaskNum returns visible row count including optional threads.
func TaskNum(list *types.DomainList, threadMode bool) int {
	if !threadMode {
		return len(list.Domains)
	}
	n := len(list.Domains)
	for _, d := range list.Domains {
		n += len(d.Threads)
	}
	return n
}
