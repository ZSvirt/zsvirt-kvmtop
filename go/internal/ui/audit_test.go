package ui

import (
	"bytes"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
	"time"
	"zsvirt-kvmtop/internal/field"
	"zsvirt-kvmtop/internal/types"
)

func TestNavigationBoundaries(t *testing.T) {
	reg := field.NewRegistry()
	s := tcell.NewSimulationScreen("")
	s.Init()
	defer s.Fini()
	s.SetSize(30, 5)
	u := &TUI{Screen: s, Registry: reg, Renderer: &Renderer{Registry: reg}}
	list := &types.DomainList{Domains: []*types.Domain{{Threads: []*types.Domain{{}, {}, {}}}}}
	mode, task, col := true, 1, 1
	u.handleKey(tcell.NewEventKey(tcell.KeyDown, 0, 0), &mode, &task, &col, 30, 5, list)
	if task != 2 {
		t.Fatalf("Down got %d", task)
	}
	u.handleKey(tcell.NewEventKey(tcell.KeyPgDn, 0, 0), &mode, &task, &col, 30, 2, list)
	if task != 3 {
		t.Fatalf("tiny page down got %d", task)
	}
	u.handleKey(tcell.NewEventKey(tcell.KeyUp, 0, 0), &mode, &task, &col, 30, 5, &types.DomainList{})
	if task != 1 {
		t.Fatalf("empty list offset %d", task)
	}
	for i := range reg.Columns {
		reg.Columns[i].Visible = false
	}
	u.handleKey(tcell.NewEventKey(tcell.KeyRight, 0, 0), &mode, &task, &col, 30, 5, list)
	if col != 1 {
		t.Fatalf("hidden fields offset %d", col)
	}
	u.Filter = true
	u.Highlight = 20
	u.drawFilter()
	if u.FilterStart > 20 || u.FilterStart+3 <= 20 {
		t.Fatal("highlight not visible")
	}
	u.handleFilterKey(tcell.NewEventKey(tcell.KeyEscape, 0, 0))
	if u.Filter {
		t.Fatal("escape ignored")
	}
	u.Filter = true
	u.handleFilterKey(tcell.NewEventKey(tcell.KeyCtrlC, 0, 0))
	if !u.Quit {
		t.Fatal("Ctrl-C ignored")
	}
}
func TestScrollCanStartAtThreadAcrossDomains(t *testing.T) {
	var b bytes.Buffer
	reg := &field.Registry{Columns: []field.Column{{Name: "VM", Width: 10, Visible: true, Kind: field.KindString}}}
	// Registry reserves the final MaxNodeNum entries for MBM columns.
	reg.Columns = append(reg.Columns, make([]field.Column, types.MaxNodeNum)...)
	r := Renderer{Out: &b, Registry: reg, ThreadMode: true, BeginTask: 4, BeginField: 1, ScreenHeight: 6}
	list := &types.DomainList{Domains: []*types.Domain{{VMName: "vm1", Threads: []*types.Domain{{VMName: "t1"}}}, {VMName: "vm2", Threads: []*types.Domain{{VMName: "t2"}, {VMName: "t3"}}}}}
	r.Draw(list)
	if !strings.Contains(b.String(), "t2") || !strings.Contains(b.String(), "t3") || strings.Contains(b.String(), "vm1") {
		t.Fatal(b.String())
	}
}
func TestFilterContinuesSamplingAndQuits(t *testing.T) {
	s := tcell.NewSimulationScreen("")
	s.Init()
	defer s.Fini()
	s.SetSize(80, 24)
	reg := field.NewRegistry()
	u := &TUI{Screen: s, Registry: reg, Renderer: &Renderer{Registry: reg, Delay: 1}, Filter: true}
	done := make(chan error, 1)
	samples := 0
	mode, task, col := false, 1, 1
	go func() {
		done <- u.Run(func() (*types.DomainList, error) { samples++; return &types.DomainList{}, nil }, 1, 3, &mode, &task, &col)
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("filter blocked timed sampling")
	}
	if samples != 3 {
		t.Fatalf("samples=%d", samples)
	}
}
