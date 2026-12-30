package field

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"
	"zsvirt-kvmtop/internal/types"
)

func TestActualInterval(t *testing.T) {
	d := &types.Domain{SampleSeconds: 2, DeltaUTime: 100, Stats: types.VCPUStats{DeltaGTime: 1000000000, DeltaSteal: 1000000000, DeltaVCPUSTime: 1000000000}}
	for _, v := range []float64{CPUUsage(d, 1, 100), GuestUsage(d, 1), StealUsage(d, 1), HypUsage(d, 1)} {
		if v != 50 {
			t.Fatalf("got %v want 50", v)
		}
	}
	d.SampleSeconds = 0
	if v := CPUUsage(d, 0, 100); math.IsNaN(v) || math.IsInf(v, 0) {
		t.Fatal(v)
	}
}
func TestUnicodeName(t *testing.T) {
	d := &types.Domain{VMName: "测试虚拟机abcdef\n"}
	s := Format(Column{Kind: KindString, Width: 10}, d, 1, 100)
	if !utf8.ValidString(s) || strings.Contains(s, "\n") {
		t.Fatalf("invalid cell %q", s)
	}
}
