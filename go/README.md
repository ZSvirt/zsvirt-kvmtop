# zsvirt-kvmtop

[English](../README.md) · [简体中文](../README.zh.md)

This directory contains the Go module for the [openEuler vmtop](https://atomgit.com/openeuler/vmtop) port. Run these commands from this directory with Go 1.21 or later.

```bash
go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o zsvirt-kvmtop ./cmd/zsvirt-kvmtop
```

Use `GOARCH=arm64` for AArch64. Check the [host requirements](../README.md#host-requirements) before running the program.

[Apache License 2.0](../LICENSE) · [Origin and notices](../NOTICE) · [Upstream license](../LICENSES/MulanPSL-2.0.txt)
