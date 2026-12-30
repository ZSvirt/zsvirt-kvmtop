# zsvirt-kvmtop

English · [简体中文](README.zh.md)

An interactive and batch monitor for KVM hosts. Start with a VM summary, then switch to the vCPU and QEMU thread view to see where CPU time goes and how often the guest exits to the hypervisor.

**Check the host first.** This tool requires a kernel that exposes a compatible `/sys/kernel/debug/kvm/vcpu_stat` interface. The repository contains the Go program only. Building it does not add the kernel interface.

## Host requirements

On the Linux KVM host, check that the statistics file and libvirt PID directory are readable. Use `virsh` to identify a running domain.

```bash
sudo test -r /sys/kernel/debug/kvm/vcpu_stat && echo "vcpu_stat is readable"
sudo ls /var/run/libvirt/qemu/
sudo virsh -c qemu:///system list
```

The collector also reads `/proc` and looks up numeric domain IDs in systemd QEMU cgroups. Run it with privileges that allow these reads. For optional memory bandwidth statistics, the host needs resctrl Memory Bandwidth Monitoring (MBM).

## Build and run

Use Go 1.21 or later. Starting at the repository root, build for the target host and run the binary there.

```bash
cd go
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o zsvirt-kvmtop ./cmd/zsvirt-kvmtop
./zsvirt-kvmtop -v
sudo ./zsvirt-kvmtop
```

For AArch64, set `GOARCH=arm64`. To run the unit tests from the module directory, use `go test ./...`. A successful cross-build does not verify the target kernel's statistics layout.

To capture five frames for domain 7, run the following from the same directory on the host. Replace `7` with the numeric ID from `virsh list`. The first frame establishes the baseline. Use at least two frames to interpret changes.

```bash
sudo ./zsvirt-kvmtop -p 7 -H -b -d 3 -n 5 > domain-7.txt
```

| Flag | Effect |
| --- | --- |
| `-p ID` | Filter by libvirt domain ID. Omit to show all detected domains. |
| `-H` | Include vCPU and other QEMU threads. |
| `-b` | Print text suitable for redirection. |
| `-d SEC` | Refresh every 1–86400 seconds. The default is 3. |
| `-n N` | Stop after N frames, including the baseline. |
| `-G` | Show available MBM bandwidth in MiB/s. |
| `-h`, `-v` | Print help or version and exit. |

In the interactive view, press `H` to toggle threads, `f` to open the field selector and Space to toggle a field. Use the arrow keys or Page Up / Page Down to navigate. Press `q` or Esc to return from the selector or quit from the main view.

## Read the counters

| Column | Interpretation |
| --- | --- |
| `%CPU` | Host CPU time from `/proc` over the measured interval. 100% is one logical CPU. A VM row includes all QEMU threads. |
| `%GUE` and `%HYP` | Time spent by vCPUs in the guest and on host-side processing. Other QEMU threads can also contribute to `%CPU`. |
| `%ST` | Time vCPUs spent waiting to be scheduled. |
| `EXTsum` | Number of VM exits during the interval. The exit categories depend on the CPU architecture. |
| `WAITmax` | Per-vCPU maximum wait in ms. A VM row sums these maxima. Other readers of the shared reset-on-read counter can affect it. |

The [CPU calculation](go/internal/field/field.go) assumes `CLK_TCK=100`. Check `getconf CLK_TCK` if host CPU readings look off. Displayed VM CPU percentages are capped at 100% per detected vCPU.

## Troubleshooting

- **Missing or short `vcpu_stat` records.** Check debugfs, read access and the kernel patch. The [amd64 parser](go/internal/vcpustat/vcpustat_amd64.go) expects at least 36 columns per row and the [arm64 parser](go/internal/vcpustat/vcpustat_arm64.go) expects 28.
- **No domains listed.** Check the selected ID, libvirt PID files and the `machine-qemu\x2d<ID>` cgroup naming pattern in `/proc/<pid>/cgroup`. The collector skips domains whose identity it cannot resolve.
- **Missing or zero MBM readings.** Check `/sys/fs/resctrl/mon_data` and monitoring groups named `qemu-<ID>` or `qemu-<ID>-…`. A missing group can appear as zero.

## Origin and license

This Go port adapts the metrics and interactive controls of [openEuler vmtop](https://atomgit.com/openeuler/vmtop). This distribution is licensed under the [Apache License 2.0](LICENSE). The [provenance notice](NOTICE) and [original MulanPSL-2.0 text](LICENSES/MulanPSL-2.0.txt) accompany the source.
