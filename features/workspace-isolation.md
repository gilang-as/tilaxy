# Feature: Workspace Isolation
**Status:** Stable
**Created:** 2026-03-02
**Last Updated:** 2026-03-02
**Related Tickets:** TXKT-0001

## Overview

Each user or team on the Tilaxi Platform operates within a fully isolated virtual machine. This isolation guarantees that workloads, filesystems, and network traffic from one workspace cannot affect another.

## Goals

- Provide full OS-level isolation per user/team workspace
- Support lightweight, fast VM startup for dev and prod modes
- Allow Aka to manage multiple isolated workspaces concurrently
- Enable OpenVSCode Server per workspace for collaborative editing

## Non-Goals

- Shared-memory or shared-filesystem workspaces (all workspaces are isolated by default)
- Bare-metal (non-VM) workspace mode

## Technical Design

### Dev Mode — QEMU

- Full-featured VM using QEMU for local development
- Supports nested virtualization for complex dev scenarios
- Slightly higher startup overhead, optimized for developer ergonomics

### Prod Mode — Firecracker microVM

- Ultra-lightweight microVM using AWS Firecracker
- Sub-second cold start times
- Minimal attack surface — no BIOS, no PCI bus, no legacy devices
- Ideal for CI/CD and production workspace deployments

### Isolation Layers

| Layer | Mechanism |
|---|---|
| Process | Independent process namespace per VM |
| Filesystem | Separate rootfs per workspace (ext4 / overlayfs) |
| Network | Per-VM virtual network interface (TAP device) |
| CPU/Memory | Hard limits enforced by hypervisor |

### Workspace Lifecycle

```
Request → Provision VM → Start Services → Attach OpenVSCode → Ready
                                                               ↓
                                              User/Aka operate in workspace
                                                               ↓
                                              Idle Timeout → Snapshot → Suspend
```

## Notes

- Snapshots allow fast resume of suspended workspaces
- Aka tracks active vs suspended workspaces and can resume on demand
- Workspace metadata (owner, status, created date) stored in platform DB

---

*Tilaxi Platform — Feature Specification*
