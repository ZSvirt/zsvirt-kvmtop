package field

import (
	"fmt"

	"zsvirt-kvmtop/internal/types"
)

func nodeColumns() []Column {
	cols := make([]Column, types.MaxNodeNum)
	for i := 0; i < types.MaxNodeNum; i++ {
		node := i
		cols[i] = Column{
			Name:    fmt.Sprintf("Node%d", node),
			Visible: false,
			Width:   10,
			Kind:    KindInt,
			Value: func(d *types.Domain) any {
				if d.BandwidthUpdated {
					return int(d.CtlBandwidth[node])
				}
				return 0
			},
		}
	}
	return cols
}

// FormatCell renders one cell with special handling for computed columns.
func FormatCell(col Column, dom *types.Domain, delay int, clkTck int64) string {
	switch col.Name {
	case "%CPU":
		col.Kind = KindFloat1
		return Format(Column{Width: col.Width, Kind: KindFloat1, Value: func(d *types.Domain) any {
			return CPUUsage(d, delay, clkTck)
		}}, dom, delay, clkTck)
	case "%ST":
		return Format(Column{Width: col.Width, Kind: KindFloat1, Value: func(d *types.Domain) any {
			return StealUsage(d, delay)
		}}, dom, delay, clkTck)
	case "%GUE":
		return Format(Column{Width: col.Width, Kind: KindFloat1, Value: func(d *types.Domain) any {
			return GuestUsage(d, delay)
		}}, dom, delay, clkTck)
	case "%HYP":
		return Format(Column{Width: col.Width, Kind: KindFloat1, Value: func(d *types.Domain) any {
			return HypUsage(d, delay)
		}}, dom, delay, clkTck)
	default:
		return Format(col, dom, delay, clkTck)
	}
}
