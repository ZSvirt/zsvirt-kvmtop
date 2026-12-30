package field

import (
	"fmt"
	"github.com/mattn/go-runewidth"
	"strings"

	"zsvirt-kvmtop/internal/types"
)

const (
	Display = true
	Hidden  = false
)

// Kind describes how a column should be rendered.
type Kind int

const (
	KindString Kind = iota
	KindInt
	KindUint
	KindFloat1
	KindFloat3
	KindChar
	KindDID
)

// Column is one displayable metric column.
type Column struct {
	Name    string
	Visible bool
	Width   int
	Kind    Kind
	Value   func(*types.Domain) any
}

// Registry holds all columns for the current architecture.
type Registry struct {
	Columns []Column
}

// VisibleColumns returns columns that should be shown.
func (r *Registry) VisibleColumns(resctrl bool, nodeNum int) []Column {
	out := make([]Column, 0, len(r.Columns))
	for i, c := range r.Columns {
		if isNodeField(i, r) {
			if resctrl && nodeIndex(i, r) < nodeNum {
				out = append(out, c)
			}
			continue
		}
		if c.Visible {
			out = append(out, c)
		}
	}
	return out
}

// ShowFieldCount counts visible columns excluding node fields logic identically to C version.
func (r *Registry) ShowFieldCount() int {
	n := 0
	for _, c := range r.Columns {
		if c.Visible {
			n++
		}
	}
	return n
}

func isNodeField(idx int, r *Registry) bool {
	return nodeIndex(idx, r) >= 0
}

func nodeIndex(idx int, r *Registry) int {
	// Node columns are always the last MaxNodeNum entries.
	start := len(r.Columns) - types.MaxNodeNum
	if idx < start {
		return -1
	}
	return idx - start
}

// Format renders one cell.
func Format(col Column, dom *types.Domain, delay int, clkTck int64) string {
	switch col.Kind {
	case KindDID:
		if dom.Type == types.IsDomain {
			return fmt.Sprintf("%*d", col.Width, dom.DomainID)
		}
		return fmt.Sprintf("%*s", col.Width, "|_")
	case KindString:
		s := strings.Map(func(r rune) rune {
			if r < ' ' || r == 127 {
				return '?'
			}
			return r
		}, dom.VMName)
		s = runewidth.Truncate(s, max(0, col.Width-2), "")
		return strings.Repeat(" ", max(0, col.Width-runewidth.StringWidth(s))) + s
	case KindInt:
		v := col.Value(dom).(int)
		return fmt.Sprintf("%*d", col.Width, v)
	case KindChar:
		return fmt.Sprintf("%*c", col.Width, dom.State)
	case KindUint:
		v := col.Value(dom).(uint64)
		return fmt.Sprintf("%*d", col.Width, v)
	case KindFloat1:
		usage := col.Value(dom).(float64)
		usage = justifyUsage(usage, dom)
		return fmt.Sprintf("%*.1f", col.Width, usage)
	case KindFloat3:
		v := col.Value(dom).(float64)
		return fmt.Sprintf("%*.3f", col.Width, v)
	default:
		return fmt.Sprintf("%*s", col.Width, "")
	}
}

func justifyUsage(usage float64, dom *types.Domain) float64 {
	max := 100.0 * float64(dom.SMPVCPUs)
	if dom.SMPVCPUs == 0 {
		max = 100.0
	}
	if usage >= max {
		return max
	}
	return usage
}

// CPUUsage returns host %CPU from proc deltas.
func CPUUsage(dom *types.Domain, delay int, clkTck int64) float64 {
	jeffies := dom.DeltaUTime + dom.DeltaSTime
	return float64(jeffies) * 100.0 / float64(clkTck) / sampleSeconds(dom, delay)
}

// GuestUsage returns guest time percent from gtime delta (nanoseconds).
func GuestUsage(dom *types.Domain, delay int) float64 {
	return float64(dom.Stats.DeltaGTime) * 100.0 / 1e9 / sampleSeconds(dom, delay)
}

// StealUsage returns steal time percent.
func StealUsage(dom *types.Domain, delay int) float64 {
	return float64(dom.Stats.DeltaSteal) * 100.0 / 1e9 / sampleSeconds(dom, delay)
}

// HypUsage returns hypervisor time percent.
func HypUsage(dom *types.Domain, delay int) float64 {
	hyp := dom.Stats.DeltaVCPUSTime
	if dom.Stats.DeltaVCPUUTime > dom.Stats.DeltaGTime {
		hyp += dom.Stats.DeltaVCPUUTime - dom.Stats.DeltaGTime
	}
	return float64(hyp) * 100.0 / 1e9 / sampleSeconds(dom, delay)
}

// ClkTck returns jiffies per second; Linux typically uses 100.
func ClkTck() int64 { return 100 }

// sampleSeconds uses the actual monotonic sampling interval, including UI or I/O delays.
func sampleSeconds(dom *types.Domain, delay int) float64 {
	if dom.SampleSeconds > 0 {
		return dom.SampleSeconds
	}
	if delay > 0 {
		return float64(delay)
	}
	return 1
}
