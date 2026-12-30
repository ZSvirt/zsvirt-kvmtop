package resctrl

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"zsvirt-kvmtop/internal/types"
)

const resctrlFilesystemDir = "/sys/fs/resctrl"

func Enabled() bool {
	_, err := os.Stat(filepath.Join(resctrlFilesystemDir, "mon_data"))
	return err == nil
}
func GetNUMANum() (int, error) { return nodeCount(resctrlFilesystemDir) }
func nodeCount(root string) (int, error) {
	entries, err := os.ReadDir(filepath.Join(root, "mon_data"))
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), "mon_L3_") {
			continue
		}
		id, err := strconv.ParseInt(strings.TrimPrefix(e.Name(), "mon_L3_"), 16, 32)
		if err == nil && id >= 0 && id < types.MaxNodeNum && int(id)+1 > n {
			n = int(id) + 1
		}
	}
	if n == 0 {
		return 0, fmt.Errorf("no resctrl monitoring domains")
	}
	return n, nil
}

type sample struct {
	values map[int]uint64
	at     time.Time
}

func readSample(path string, nodes int) (sample, error) {
	s := sample{values: make(map[int]uint64), at: time.Now()}
	for node := 0; node < nodes; node++ {
		data, err := os.ReadFile(filepath.Join(path, fmt.Sprintf("mon_L3_%02x", node), "mbm_total_bytes"))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return s, err
		}
		value, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
		if err != nil {
			return s, err
		}
		s.values[node] = value
	}
	if len(s.values) == 0 {
		return s, fmt.Errorf("no MBM samples")
	}
	return s, nil
}
func rates(before, after sample) (map[int]int64, error) {
	seconds := after.at.Sub(before.at).Seconds()
	if seconds <= 0 {
		return nil, fmt.Errorf("invalid MBM interval")
	}
	result := make(map[int]int64)
	for node, newValue := range after.values {
		oldValue, ok := before.values[node]
		if !ok || newValue < oldValue {
			return nil, fmt.Errorf("MBM counter reset")
		}
		result[node] = int64(float64(newValue-oldValue) / seconds / (1024 * 1024))
	}
	return result, nil
}
func groupMatches(name string, id int) bool {
	prefix := fmt.Sprintf("qemu-%d", id)
	return name == prefix || strings.HasPrefix(name, prefix+"-")
}

// RefreshDomainsBandwidth samples the standard cumulative-byte resctrl ABI.
func RefreshDomainsBandwidth(now *types.DomainList) { refreshAt(now, resctrlFilesystemDir, time.Sleep) }
func refreshAt(now *types.DomainList, root string, pause func(time.Duration)) {
	nodes, err := nodeCount(root)
	if err != nil {
		return
	}
	now.NodeNum = nodes
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	// Root includes its MON groups, but excludes sibling CTRL_MON groups.
	paths := map[string]string{"": filepath.Join(root, "mon_data")}
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "mon_groups" || e.Name() == "mon_data" {
			continue
		}
		p := filepath.Join(root, e.Name(), "mon_data")
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			paths[e.Name()] = p
		}
	}
	before := make(map[string]sample)
	for name, path := range paths {
		if s, err := readSample(path, nodes); err == nil {
			before[name] = s
		}
	}
	pause(20 * time.Millisecond)
	for name, path := range paths {
		old, ok := before[name]
		if !ok {
			continue
		}
		next, err := readSample(path, nodes)
		if err != nil {
			continue
		}
		mb, err := rates(old, next)
		if err != nil {
			continue
		}
		for node, v := range mb {
			now.Bandwidth[node] += v
		}
		for _, dom := range now.Domains {
			if groupMatches(name, dom.DomainID) {
				for node, v := range mb {
					dom.CtlBandwidth[node] += v
				}
				dom.BandwidthUpdated = true
			}
		}
	}
}
