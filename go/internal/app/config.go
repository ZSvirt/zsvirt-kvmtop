package app

import (
	"flag"
	"fmt"
	"os"
)

const Version = "0.1.2-go"

// Config holds CLI options matching the original zsvirt-kvmtop.
type Config struct {
	Delay        int
	ThreadMode   bool
	DisplayLoops int
	BatchMode    bool
	MonitorID    int
	ResctrlParam bool
	ShowHelp     bool
	ShowVersion  bool
}

// ParseFlags parses command line arguments.
func ParseFlags() (*Config, error) {
	cfg := &Config{Delay: 3, DisplayLoops: -1, MonitorID: -1}
	flag.IntVar(&cfg.Delay, "d", 3, "refresh interval in seconds")
	flag.BoolVar(&cfg.ThreadMode, "H", false, "display VM thread information")
	flag.IntVar(&cfg.DisplayLoops, "n", -1, "number of refresh times before quit")
	flag.BoolVar(&cfg.BatchMode, "b", false, "output as text for redirection")
	flag.IntVar(&cfg.MonitorID, "p", -1, "monitor specific domain id")
	flag.BoolVar(&cfg.ResctrlParam, "G", false, "display bandwidth information if resctrl mounted")
	showHelp := flag.Bool("h", false, "print help and exit")
	showVersion := flag.Bool("v", false, "show version and exit")
	flag.Parse()

	cfg.ShowHelp = *showHelp
	cfg.ShowVersion = *showVersion
	if cfg.Delay <= 0 || cfg.Delay > 86400 {
		return nil, fmt.Errorf("refresh interval must be between 1 and 86400 seconds")
	}
	if cfg.DisplayLoops < 0 && cfg.DisplayLoops != -1 {
		return nil, fmt.Errorf("invalid display loop count")
	}
	if cfg.MonitorID < 0 && cfg.MonitorID != -1 {
		return nil, fmt.Errorf("invalid monitor id")
	}
	return cfg, nil
}

// PrintHelp prints usage text.
func PrintHelp() {
	fmt.Print(`usage: zsvirt-kvmtop [option] [arg]
-b     :output as text, which can be used for redirections
-d sec :set the refresh interval to secs
-h     :print this help message and exit
-H     :displays VM thread information
-n num :set the number of refresh times before automatic quit
-v     :show VMTOP version and exit
-p id  :monitor specific domain id
-G     :display bandwidth information if resctrl mounted
`)
}

// ExitIfInfoCommands handles -h / -v.
func ExitIfInfoCommands(cfg *Config) {
	if cfg.ShowVersion {
		fmt.Printf("zsvirt-kvmtop-%s\n", Version)
		os.Exit(0)
	}
	if cfg.ShowHelp {
		PrintHelp()
		os.Exit(0)
	}
}
