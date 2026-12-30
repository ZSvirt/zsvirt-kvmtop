package app

import (
	"fmt"
	"os"

	"zsvirt-kvmtop/internal/domain"
	"zsvirt-kvmtop/internal/field"
	"zsvirt-kvmtop/internal/resctrl"
	"zsvirt-kvmtop/internal/types"
	"zsvirt-kvmtop/internal/ui"
)

// App is the top-level zsvirt-kvmtop runtime.
type App struct {
	Cfg      *Config
	Registry *field.Registry
	Domains  domain.Manager
	Cur      types.DomainList
	Prev     types.DomainList
}

// New creates an application instance.
func New(cfg *Config) *App {
	return &App{
		Cfg:      cfg,
		Registry: field.NewRegistry(),
		Domains:  domain.Manager{MonitorID: cfg.MonitorID},
	}
}

// Run executes batch or interactive mode.
func (a *App) Run() error {
	if a.Cfg.ResctrlParam && !resctrl.Enabled() {
		fmt.Fprintln(os.Stderr, "zsvirt-kvmtop: resctrl MBM is unavailable; bandwidth columns are disabled")
	}
	renderer := &ui.Renderer{
		Out:        os.Stdout,
		Registry:   a.Registry,
		Delay:      a.Cfg.Delay,
		ThreadMode: a.Cfg.ThreadMode,
		Version:    Version,
		BeginTask:  1,
		BeginField: 1,
	}

	refresh := func() (*types.DomainList, error) {
		if err := a.Domains.Refresh(&a.Cur, &a.Prev); err != nil {
			return nil, err
		}
		resctrlOn := a.Cfg.ResctrlParam && resctrl.Enabled()
		renderer.Resctrl = resctrlOn
		if resctrlOn {
			resctrl.RefreshDomainsBandwidth(&a.Cur)
		}
		return &a.Cur, nil
	}

	if a.Cfg.BatchMode {
		loops := a.Cfg.DisplayLoops
		for {
			if _, err := refresh(); err != nil {
				return err
			}
			renderer.Draw(&a.Cur)
			if loops > 0 {
				loops--
			}
			if loops == 0 {
				break
			}
			ui.Sleep(a.Cfg.Delay)
		}
		return nil
	}

	tui, err := ui.NewTUI(a.Registry, renderer)
	if err != nil {
		return fmt.Errorf("init terminal ui: %w", err)
	}
	defer tui.Close()

	threadMode := a.Cfg.ThreadMode
	beginTask := 1
	beginField := 1
	return tui.Run(refresh, a.Cfg.Delay, a.Cfg.DisplayLoops, &threadMode, &beginTask, &beginField)
}
