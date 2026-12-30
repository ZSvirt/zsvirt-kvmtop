//go:build !linux

package main

import "fmt"
import "os"

func main() {
	fmt.Fprintln(os.Stderr, "zsvirt-kvmtop requires Linux (/proc, debugfs kvm vcpu_stat)")
	os.Exit(1)
}
