package domain

import "testing"

func TestCgroupFormats(t *testing.T) {
	for _, s := range []string{`4:cpuset:/machine.slice/machine-qemu\x2d12\x2dvm.scope/libvirt/emulator`, `4:cpu,cpuset:/machine.slice/machine-qemu\x2d12\x2dvm.scope`, `0::/machine.slice/machine-qemu\x2d12\x2dvm.scope`} {
		if got := parseCgroupID(s); got != 12 {
			t.Fatalf("%q: %d", s, got)
		}
	}
	if parseCgroupID("junk") != -1 {
		t.Fatal("accepted invalid cgroup")
	}
}
