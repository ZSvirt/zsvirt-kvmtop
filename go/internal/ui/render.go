package ui

import (
	"fmt"
	"io"
	"strings"
	"time"

	"zsvirt-kvmtop/internal/domain"
	"zsvirt-kvmtop/internal/field"
	"zsvirt-kvmtop/internal/types"
	"zsvirt-kvmtop/internal/util"
)

// Renderer draws one refresh frame.
type Renderer struct {
	Out          io.Writer
	Registry     *field.Registry
	Delay        int
	ThreadMode   bool
	Resctrl      bool
	BeginTask    int
	BeginField   int
	ScreenWidth  int
	ScreenHeight int
	Version      string
}

// Draw prints summary, header, and domain rows.
func (r *Renderer) Draw(list *types.DomainList) {
	clk := field.ClkTck()
	fmt.Fprintf(r.Out, "zsvirt-kvmtop - %s - %s\n", util.TimeString(), r.Version)
	fmt.Fprintf(r.Out, "Domains: %d running\n", len(list.Domains))

	if r.Resctrl {
		var hostTotal int64
		for i := 0; i < list.NodeNum; i++ {
			hostTotal += list.Bandwidth[i]
		}
		fmt.Fprintf(r.Out, "MiB/s MBM:    %d hosttotal\n", hostTotal)
		for i := 0; i < list.NodeNum; i++ {
			fmt.Fprintf(r.Out, "Node%d:    %d mbmtotal\n", i, list.Bandwidth[i])
		}
	}

	fmt.Fprintln(r.Out)
	cols := r.visibleColumns(list)
	r.drawHeader(cols)
	r.drawRows(list, cols, clk)
}

func (r *Renderer) visibleColumns(list *types.DomainList) []field.Column {
	all := r.Registry.Columns
	out := make([]field.Column, 0, len(all))
	for i, c := range all {
		if i >= len(all)-types.MaxNodeNum {
			node := i - (len(all) - types.MaxNodeNum)
			if r.Resctrl && node < list.NodeNum {
				c.Visible = true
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

func (r *Renderer) drawHeader(cols []field.Column) {
	width := 0
	showField := 0
	for i, col := range cols {
		show := i < 2
		if !show {
			showField++
			show = showField >= r.BeginField
		}
		if show {
			width += col.Width
			if r.ScreenWidth > 0 && width > r.ScreenWidth {
				break
			}
			fmt.Fprintf(r.Out, "%*s", col.Width, col.Name)
		}
	}
	fmt.Fprintln(r.Out)
}

func (r *Renderer) drawRows(list *types.DomainList, cols []field.Column, clk int64) {
	shown := 0
	for _, dom := range list.Domains {
		r.drawTask(dom, cols, clk, &shown)
		if r.ThreadMode {
			for _, th := range dom.Threads {
				r.drawTask(th, cols, clk, &shown)
			}
		}
	}
}
func (r *Renderer) drawTask(dom *types.Domain, cols []field.Column, clk int64, shown *int) bool {
	*shown++
	if *shown < r.BeginTask {
		return true
	}
	if r.ScreenHeight > 0 && *shown-r.BeginTask >= max(0, r.ScreenHeight-4) {
		return false
	}

	width := 0
	showField := 0
	for i, col := range cols {
		show := i < 2
		if !show {
			showField++
			show = showField >= r.BeginField
		}
		if show {
			width += col.Width
			if r.ScreenWidth > 0 && width > r.ScreenWidth {
				break
			}
			fmt.Fprint(r.Out, field.FormatCell(col, dom, r.Delay, clk))
		}
	}
	fmt.Fprintln(r.Out)
	return true
}

// Sleep waits one refresh interval in batch mode.
func Sleep(delay int) {
	time.Sleep(time.Duration(delay) * time.Second)
}

// TaskNum exposes domain.TaskNum for scrolling.
func TaskNum(list *types.DomainList, threadMode bool) int {
	return domain.TaskNum(list, threadMode)
}

// FilterHelp is shown in field filter UI.
const FilterHelp = `field filter - select which field to be showed
Use up/down to navigate, use space to set whether chosen filed to be showed
'q' to quit to normal display
`

// ColumnNames returns all column names for filter UI.
func ColumnNames(reg *field.Registry) []string {
	names := make([]string, len(reg.Columns))
	for i, c := range reg.Columns {
		names[i] = c.Name
	}
	return names
}

// ToggleColumn flips visibility for filter UI.
func ToggleColumn(reg *field.Registry, idx int) {
	if idx >= 0 && idx < len(reg.Columns) {
		reg.Columns[idx].Visible = !reg.Columns[idx].Visible
	}
}

// FilterScreen renders the field filter as plain text (for tests / fallback).
func FilterScreen(reg *field.Registry, highlight int) string {
	var b strings.Builder
	b.WriteString(FilterHelp)
	b.WriteByte('\n')
	for i, c := range reg.Columns {
		mark := ' '
		if c.Visible {
			mark = '*'
		}
		line := fmt.Sprintf("%c %s\n", mark, c.Name)
		if i == highlight {
			line = ">" + line
		}
		b.WriteString(line)
	}
	return b.String()
}
