package field

import (
	"testing"
	"zsvirt-kvmtop/internal/types"
)

func TestHypUsageDoesNotUnderflow(t *testing.T) {
	d := &types.Domain{Stats: types.VCPUStats{DeltaVCPUUTime: 100, DeltaGTime: 101, DeltaVCPUSTime: 100000000}}
	if got := HypUsage(d, 1); got != 10 {
		t.Fatalf("got %v want 10", got)
	}
}
