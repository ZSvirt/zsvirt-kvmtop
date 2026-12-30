package resctrl

import (
	"os"
	"path/filepath"
	"testing"
	"time"
	"zsvirt-kvmtop/internal/types"
)

func TestRatesAndReset(t *testing.T) {
	at := time.Now()
	a := sample{map[int]uint64{0: 100 * 1024 * 1024}, at}
	b := sample{map[int]uint64{0: 104 * 1024 * 1024}, at.Add(2 * time.Second)}
	v, err := rates(a, b)
	if err != nil || v[0] != 2 {
		t.Fatalf("%v %v", v, err)
	}
	b.values[0] = 1
	if _, err = rates(a, b); err == nil {
		t.Fatal("counter reset accepted")
	}
}
func TestGroupIDBoundary(t *testing.T) {
	if groupMatches("qemu-10-vm", 1) || !groupMatches("qemu-1-vm", 1) {
		t.Fatal("domain prefix collision")
	}
}
func TestStandardPathsAndNoDoubleCounting(t *testing.T) {
	root := t.TempDir()
	paths := []string{filepath.Join(root, "mon_data", "mon_L3_00"), filepath.Join(root, "qemu-1-vm", "mon_data", "mon_L3_00"), filepath.Join(root, "qemu-10-other", "mon_data", "mon_L3_00")}
	for _, p := range paths {
		os.MkdirAll(p, 0700)
		os.WriteFile(filepath.Join(p, "mbm_total_bytes"), []byte("0"), 0600)
	}
	list := &types.DomainList{Domains: []*types.Domain{{DomainID: 1}, {DomainID: 10}}}
	refreshAt(list, root, func(_ time.Duration) {
		time.Sleep(20 * time.Millisecond)
		for _, p := range paths {
			os.WriteFile(filepath.Join(p, "mbm_total_bytes"), []byte("1048576"), 0600)
		}
	})
	if !list.Domains[0].BandwidthUpdated || !list.Domains[1].BandwidthUpdated || list.NodeNum != 1 {
		t.Fatalf("%+v", list)
	}
	if list.Bandwidth[0] <= 0 || list.Domains[0].CtlBandwidth[0] <= 0 {
		t.Fatal("no rate calculated")
	}
	if list.Bandwidth[0] < list.Domains[0].CtlBandwidth[0]+list.Domains[1].CtlBandwidth[0] {
		t.Fatal("host groups missing")
	}
}
