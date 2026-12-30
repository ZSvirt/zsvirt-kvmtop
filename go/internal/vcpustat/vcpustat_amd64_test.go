//go:build amd64

package vcpustat

import (
	"strconv"
	"strings"
	"testing"
	"zsvirt-kvmtop/internal/types"
)

func TestKernelColumnCompatibility(t *testing.T) {
	for _, count := range []int{36, 37} {
		fields := make([]string, count)
		for i := range fields {
			fields[i] = strconv.Itoa(i + 1)
		}
		var d types.Domain
		if err := parseVCPUStatLine(" "+strings.Join(fields, " "), &d); err != nil {
			t.Fatal(err)
		}
		if d.Stats.PID != 1 || d.Stats.Arch.Exits != 6 || d.Stats.Arch.IOExits != 7 || d.Stats.Arch.PauseExits != 31 || d.Stats.Steal != 32 || d.Stats.StMax != 33 || d.Stats.VCPUUTime != 34 || d.Stats.VCPUSTime != 35 || d.Stats.GTime != 36 {
			t.Fatalf("shifted ABI: %+v", d.Stats)
		}
		fields[35] = "invalid"
		if err := parseVCPUStatLine(strings.Join(fields, " "), &d); err == nil {
			t.Fatal("invalid guest time accepted")
		}
	}
}

func TestMoreThan1024VCPUs(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 1500; i++ {
		b.WriteString(strconv.Itoa(i))
		for j := 1; j < 37; j++ {
			b.WriteString(" 0")
		}
		b.WriteByte('\n')
	}
	list, err := readVCPUList(strings.NewReader(b.String()))
	if err != nil || len(list) != 1500 {
		t.Fatalf("len=%d err=%v", len(list), err)
	}
}
