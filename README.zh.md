# zsvirt-kvmtop

[English](README.md) · 简体中文

在 KVM 宿主机上查看虚拟机及其 vCPU、QEMU 线程的 CPU 占用、调度等待和虚拟机退出次数。可以用交互界面定位忙碌的线程，也可以定时采样并将结果保存为文本。

**先检查内核接口。** 本工具依赖宿主机内核提供兼容的 `/sys/kernel/debug/kvm/vcpu_stat`。仓库只包含 Go 用户态程序，编译程序不会给内核添加该接口。

## 检查宿主机

在 Linux KVM 宿主机上确认统计文件和 libvirt 的 PID 目录可读，再用 `virsh` 查看正在运行的虚拟机。

```bash
sudo test -r /sys/kernel/debug/kvm/vcpu_stat && echo "vcpu_stat is readable"
sudo ls /var/run/libvirt/qemu/
sudo virsh -c qemu:///system list
```

程序还会读取 `/proc`，从 systemd 管理的 QEMU cgroup 提取虚拟机的数字域 ID。通常需要 root 权限。查看内存带宽还需要主机支持 resctrl 的内存带宽监测功能（MBM）。

## 编译和运行

使用 Go 1.21 或更新版本。从仓库根目录进入 Go 模块目录，按目标主机架构编译，再在目标主机运行。

```bash
cd go
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o zsvirt-kvmtop ./cmd/zsvirt-kvmtop
./zsvirt-kvmtop -v
sudo ./zsvirt-kvmtop
```

在 AArch64 上使用 `GOARCH=arm64`。在模块目录执行 `go test ./...` 可运行单元测试。交叉编译成功后，仍需在目标主机核对内核统计接口的字段布局。

例如，采集域 ID 为 7 的虚拟机及其线程，每 3 秒刷新一次，共 5 帧。请将 `7` 换成 `virsh list` 显示的数字域 ID。首帧用于建立基线，查看增量时至少采集两帧。

```bash
sudo ./zsvirt-kvmtop -p 7 -H -b -d 3 -n 5 > domain-7.txt
```

| 参数 | 用途 |
| --- | --- |
| `-p ID` | 按 libvirt 数字域 ID 过滤。省略时显示全部可识别的虚拟机。 |
| `-H` | 展开 vCPU 和其他 QEMU 线程。 |
| `-b` | 以纯文本输出，便于保存。 |
| `-d SEC` | 刷新间隔为 1–86400 秒，默认 3 秒。 |
| `-n N` | 显示 N 帧后退出，含首帧。 |
| `-G` | 显示可用的 MBM 内存带宽，单位为 MiB/s。 |
| `-h`、`-v` | 打印帮助或版本后退出。 |

在交互界面按 `H` 切换线程视图，按 `f` 进入字段选择页，按空格切换字段显示。用方向键或 Page Up / Page Down 浏览。按 `q` 或 Esc 可从字段页返回，在主界面按这两个键可退出。

## 理解指标

| 列名 | 含义 |
| --- | --- |
| `%CPU` | 根据 `/proc` 的 CPU 时间增量和实际采样间隔计算。100% 代表占用一个逻辑 CPU。虚拟机汇总行包含全部 QEMU 线程。 |
| `%GUE` 和 `%HYP` | vCPU 在来宾系统内执行和在宿主机侧处理任务的时间占比。其他 QEMU 线程也会贡献 `%CPU`。 |
| `%ST` | vCPU 等待调度的时间占比。 |
| `EXTsum` | 采样区间内的虚拟机退出次数，具体退出类型随处理器架构而异。 |
| `WAITmax` | 每个 vCPU 的最大等待时间，单位为毫秒。汇总行为各 vCPU 最大值之和。该计数器读取后清零，多个采集器可能相互影响。 |

[CPU 使用率计算](go/internal/field/field.go)采用 `CLK_TCK=100`。若数值与预期差异较大，请用 `getconf CLK_TCK` 核对。虚拟机 CPU 百分比的显示上限为识别到的 vCPU 数量乘以 100%。

## 常见问题

- **找不到 `vcpu_stat` 或列数不足**。检查 debugfs 挂载、读取权限和内核补丁。[amd64 解析器](go/internal/vcpustat/vcpustat_amd64.go)每行至少需要 36 列，[arm64 解析器](go/internal/vcpustat/vcpustat_arm64.go)至少需要 28 列。
- **看不到虚拟机**。检查域 ID、libvirt PID 文件，以及 `/proc/<pid>/cgroup` 中是否存在 `machine-qemu\x2d<ID>` 格式的条目。程序会跳过无法识别的虚拟机。
- **没有带宽列或数值为零**。检查 `/sys/fs/resctrl/mon_data` 和 `qemu-<ID>` 或 `qemu-<ID>-…` 监测组。缺少匹配的组时也可能显示为零。

## 来源和许可证

Go 版本基于 [openEuler vmtop](https://atomgit.com/openeuler/vmtop) 的指标和交互方式移植。本发行版采用 [Apache License 2.0](LICENSE)，随附[来源说明](NOTICE)和[原木兰宽松许可证第 2 版](LICENSES/MulanPSL-2.0.txt)。
