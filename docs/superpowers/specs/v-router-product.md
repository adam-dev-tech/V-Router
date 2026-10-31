<!-- SPDX-License-Identifier: GPL-2.0-or-later -->
<!-- Copyright (C) 2026 Adam -->

# V-Router Product Specification

## Goal

Create an open-source router product for home and small/medium enterprise use, based on OpenWrt rather than reimplementing its kernel, networking stack, or package manager.

## Decisions and baseline

- **Owner-confirmed scope (2026-10-28):** OpenWrt-based approach; proposed home/SMB first-release features; defer HA, RADIUS/802.1X, and fleet management; confirm x86/64 QEMU plus four-port 2.5-GbE x86 gateway and separate supported Wi-Fi 6 AP direction; keep the provisional throughput goals; confirm bilingual colorful CLI and project-local Podman isolation. Exact physical models remain to be selected.
- Base the first reproducible build on OpenWrt 25.12.6, release commit `64900e756efa667774214f9c6b17c113222e01f7`. Keep the existing moving `openwrt` checkout untouched; use `openwrt-25.12.6` as the stable build tree.
- Use the `packages`, `luci`, and `routing` feeds pinned in `resources/feeds-v25.12.conf`. Add V-Router code as a separate feed; do not patch OpenWrt core for product features.
- Start development and automated firmware boot tests on `x86/64` in QEMU. Recommend an x86_64 gateway with four 2.5-GbE ports and an SSD for the physical reference platform, paired with a separate, OpenWrt-supported Wi-Fi 6 access point. Select exact models only after checking the official device database, chipset/driver support, recovery method, and Indonesian regulatory settings.
- Include IPv4/IPv6, NAT/firewall, DHCP/DNS, VLANs, supported-AP Wi-Fi, VPN, QoS/SQM, multi-WAN/failover, LuCI, SSH, monitoring/logging/alerts, secure updates and rollback, and a V-Router CLI.
- Support English (`en`) and Indonesian (`id`) in LuCI and V-Router CLI. English is the fallback for untranslated strings.
- Use `vrouterctl interface list` and `vrouterctl system status` for initial CLI commands. Human output uses aligned box tables, cyan headers, green healthy states, red failures, and yellow warnings. Keep text labels visible; honor `NO_COLOR`, suppress ANSI for non-TTY output, and support `--output table|json|csv`.
- Use a project-local Python `.venv` only for Python helper tools. Run OpenWrt's native build toolchain in rootless Podman with image storage, build outputs, and caches located under `V-Router`; do not install host packages or use the default home-directory Podman store.
- Provisional physical performance goals, to be measured and confirmed on the selected platform: at least 2 Gbit/s stateful NAT/firewall throughput and 500 Mbit/s WireGuard throughput on the 2.5-GbE reference gateway. Publish reproducible test conditions with every result.
- Keep the initial release to a reliable home/SMB gateway. Treat 802.1X/RADIUS, active/standby gateway HA, centralized fleet management, and formal enterprise compliance as a separate phase unless the product owner explicitly adds them to the first release.
- Add a regression test for every V-Router bug fix. Never silently patch upstream OpenWrt; isolate necessary fixes in a documented downstream patch and submit upstream where appropriate.
- Do not flash physical hardware as part of this plan.

## Current project facts

- `/home/mo/Work/V-Router` was not a Git repository when planning began; `openwrt/` is a clean upstream Git checkout on the moving `main` branch.
- `openwrt-25.12.6/` is a separate detached worktree. The `v25.12.6` annotated tag signature has been verified using a project-local GPG keyring. The signature's signing-subkey fingerprint is `CB3D3FB8071DF89C179B0B43F1B767859CB2EBC7`; the primary key fingerprint is `B8FBF3F0AB564EE84F7FB1D393DD20630910B515`. The public key is stored under `resources/`; do not commit generated GPG keyring/trust files.
- The three additional feeds have been downloaded at the exact pinned commits. No firmware image has been downloaded or flashed.
- The machine has 12 logical CPUs, 15 GiB RAM (about 10 GiB available at inspection), and 386 GiB free disk. Podman is installed; Docker's daemon is not accessible to this user. Podman's default image store is under `/home/mo/.local`, so it must not be used for this project.

## Acceptance criteria

- A clean checkout can create the same x86/64 configuration and firmware image using only the pinned OpenWrt and feed revisions, without installing build dependencies on the host.
- QEMU smoke tests verify boot, WAN/LAN interface setup, IPv4/IPv6 routing, firewall defaults, DHCP/DNS, and rollback behavior.
- CLI output is aligned at narrow terminal widths, handles long and Unicode values, never leaks ANSI into JSON/CSV or redirected output, and returns explicit errors when status data cannot be read.
- LuCI and CLI strings render in English and Indonesian, with English fallback.
- Feature claims are backed by repeatable throughput, latency-under-load, failover, upgrade/recovery, and security-update tests on the chosen hardware; untested features are not advertised as production-ready.
