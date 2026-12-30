package ui

import (
	"github.com/gdamore/tcell/v2"
	"sync/atomic"
	"testing"
	"time"
	"zsvirt-kvmtop/internal/field"
	"zsvirt-kvmtop/internal/types"
)

func TestKeyboardDoesNotResampleOrLeakPollers(t *testing.T) {
	screen := tcell.NewSimulationScreen("")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(160, 30)
	reg := field.NewRegistry()
	tui := &TUI{Screen: screen, Registry: reg, Renderer: &Renderer{Registry: reg, Delay: 1}}
	samples := make(chan struct{}, 10)
	var count atomic.Int32
	threadMode, beginTask, beginField := false, 1, 1
	done := make(chan error, 1)
	go func() {
		done <- tui.Run(func() (*types.DomainList, error) {
			count.Add(1)
			samples <- struct{}{}
			return &types.DomainList{}, nil
		}, 1, -1, &threadMode, &beginTask, &beginField)
	}()
	for i := 0; i < 3; i++ {
		select {
		case <-samples:
		case <-time.After(4 * time.Second):
			t.Fatal("refresh stalled")
		}
	}
	for _, r := range []rune{'H', 'f', 'q', 'q'} {
		screen.InjectKey(tcell.KeyRune, r, tcell.ModNone)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("keyboard quit stalled")
	}
	if count.Load() != 3 {
		t.Fatalf("keypress resampled counters: %d", count.Load())
	}
	if !threadMode {
		t.Fatal("H key did not toggle threads")
	}
}
