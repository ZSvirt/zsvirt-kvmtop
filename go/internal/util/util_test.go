package util

import "testing"

func TestCounterReset(t *testing.T) {
	if CalcDelta(2, 100, 99) != 0 || CalcDelta(110, 100, 99) != 10 {
		t.Fatal("stale delta reused")
	}
}
