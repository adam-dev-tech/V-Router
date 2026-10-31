<!-- SPDX-License-Identifier: GPL-2.0-or-later -->
<!-- Copyright (C) 2026 Adam -->

# V-Router Product Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver a reproducible, isolated OpenWrt-based home/SMB router product with bilingual LuCI, a colorful table CLI, and tested networking and recovery behavior.

**Architecture:** Keep upstream OpenWrt 25.12.6 and its package feeds pinned; put all V-Router packages, defaults, UI, and patches in a separate local feed. Develop and build in rootless Podman with project-local storage, then validate generated images in QEMU before selecting and testing physical hardware.

**Tech Stack:** OpenWrt 25.12.6 / Linux networking / apk; Go CLI using ubus JSON; LuCI; gettext PO translations; rootless Podman; QEMU; Go, package, and image smoke tests.

**Spec:** `docs/superpowers/specs/v-router-product.md`

## Global Constraints

- Base source: OpenWrt 25.12.6, commit `64900e756efa667774214f9c6b17c113222e01f7`.
- Feed commits: packages `15431dc76799d474a2efa594275708679257c00b`; LuCI `75a306df84a020c57a631ef5b4c02ace56d93387`; routing `48c808034414a2112cf9d5261a20a320e8d0d170`.
- First image target: `x86/64`; initial hardware recommendation: four 2.5-GbE x86_64 gateway ports plus a separately supported Wi-Fi 6 AP; Indonesia regulatory domain.
- Product scope: IPv4/IPv6, firewall/NAT, DHCP/DNS, VLANs, Wi-Fi through the supported AP, VPN, QoS/SQM, multi-WAN/failover, LuCI, SSH, monitoring/logs/alerts, secure updates and rollback, and the V-Router CLI.
- Locales: English (`en`) and Indonesian (`id`), English fallback.
- CLI contract: `vrouterctl interface list`, `vrouterctl system status`, and `--output table|json|csv`; table colors are cyan headers, green healthy states, red failures, yellow warnings. Honor `NO_COLOR` and disable ANSI when stdout is not a TTY.
- Keep upstream source clean. Do not install host dependencies, use Podman's default home-directory store, or flash a physical device.
- Initial build concurrency starts at `make -j4` due to the host's 15 GiB RAM; raise it only after observing container memory use.
- Provisional performance targets on the final 2.5-GbE reference platform: ≥2 Gbit/s stateful NAT/firewall and ≥500 Mbit/s WireGuard, with documented test conditions.
- Every V-Router bug fix adds a regression test; upstream defects stay isolated in a downstream patch until accepted upstream.

## Review Focus

- **Redirected stdout / `NO_COLOR`:** `TestRenderPipedOutputHasNoANSI` and `TestRenderHonorsNoColor` in `vrouter-feed/vrouter-cli/internal/output/table_test.go`; verify JSON/CSV never contain color escapes.
- **Narrow terminals and long/Unicode values:** `TestRenderFitsNarrowTerminal` and `TestRenderAlignsUnicodeColumns` in the same file.
- **Unavailable or malformed ubus data:** `TestInterfaceListReturnsUbusError` in `vrouter-feed/vrouter-cli/internal/router/interfaces_test.go`; errors must be explicit, not empty success-shaped tables.
- **Missing Indonesian strings:** `TestIndonesianCatalogFallsBackToEnglish` in `vrouter-feed/vrouter-cli/internal/i18n/i18n_test.go` and LuCI translation checks in Task 4.
- **Interrupted upgrade / failed boot:** QEMU test `TestSysupgradeRollbackAfterInterruptedBoot` in `tests/qemu/upgrade_test.py`; the prior image must remain recoverable.

---

### Task 1: Create a versioned project layer and isolated build environment

**Files:**
- Create: `.gitignore`, `.container/Containerfile`, `.container/dev.sh`, `requirements-dev.txt`
- Track: `resources/feeds-v25.12.conf`
- Test: `tests/environment/test_isolation.py`
- Keep external source trees `openwrt/` and `openwrt-25.12.6/` excluded from the V-Router repository.

**Interfaces:**
- `.container/dev.sh <command>` runs the requested build/test command in rootless Podman, with its graphroot and runroot under the V-Router directory.
- Python helpers use `.venv`; OpenWrt compiler dependencies live only in the container image.
- Project scripts consume the already-pinned feed config and never update feeds from a moving branch.

- [ ] **Step 1: Write isolation tests** `test_podman_storage_is_project_local` and `test_source_worktrees_are_not_staged`.
- [ ] **Step 2: Run** `python -m pytest tests/environment/test_isolation.py -v`; confirm it fails before the wrapper/config exists.
- [ ] **Step 3: Add the minimal project Git root and ignore rules**, excluding both OpenWrt worktrees, container storage, build outputs, and `.venv` while tracking docs, feed pins, tests, and V-Router packages.
- [ ] **Step 4: Add a rootless Podman wrapper** that sets explicit project-local `--root` and `--runroot`, mounts only the project, uses the pinned container base image, and provides an interactive Python `.venv` without host package installation.
- [ ] **Step 5: Run** `python -m pytest tests/environment/test_isolation.py -v`; expect PASS and verify no image/cache writes appear under `/home/mo/.local/share/containers`.
- [ ] **Step 6: Build the container and run OpenWrt prerequisite checks** with `make -j4 defconfig` for `x86/64`; record the container image digest and build config.
- [ ] **Step 7: Commit** `chore: establish isolated reproducible build environment`.

### Task 2: Add the V-Router package feed and safe network defaults

**Files:**
- Create: `vrouter-feed/vrouter-base/Makefile`
- Create: `vrouter-feed/vrouter-base/files/etc/uci-defaults/90-vrouter-network`
- Create: `config/x86-64.diffconfig`
- Create: `tests/config/test_vrouter_defaults.py`

**Interfaces:**
- Install V-Router as a local `src-link vrouter` feed; do not edit OpenWrt core.
- The package uses existing OpenWrt `netifd`, `firewall4`/nftables, `dnsmasq`, and `odhcpd` services.
- Defaults provide a documented WAN/LAN/VLAN baseline with firewall zones defaulting to deny unsolicited inbound traffic.

- [ ] **Step 1: Write failing tests** `test_defaults_enable_ipv4_ipv6_and_dns`, `test_wan_is_not_bridged_to_lan`, and `test_firewall_denies_unsolicited_wan_input`.
- [ ] **Step 2: Run** `python -m pytest tests/config/test_vrouter_defaults.py -v`; expect failure because the package does not exist.
- [ ] **Step 3: Implement** the package recipe, idempotent UCI defaults, and minimal x86/64 diffconfig; preserve upstream default behavior outside V-Router's explicit configuration.
- [ ] **Step 4: Run** the focused pytest tests and `make defconfig`; expect all assertions to pass and no unknown config symbols.
- [ ] **Step 5: Commit** `feat: add safe V-Router network defaults`.

### Task 3: Implement `vrouterctl` table, JSON, and CSV output

**Files:**
- Create: `vrouter-feed/vrouter-cli/Makefile`
- Create: `vrouter-feed/vrouter-cli/src/main.go`
- Create: `vrouter-feed/vrouter-cli/src/router/interfaces.go`
- Create: `vrouter-feed/vrouter-cli/src/output/table.go`
- Create: `vrouter-feed/vrouter-cli/src/output/table_test.go`
- Create: `vrouter-feed/vrouter-cli/src/i18n/messages.go` and `messages_test.go`
- Create: `vrouter-feed/vrouter-cli/src/router/interfaces_test.go`

**Interfaces:**
- `RenderTable(rows []Row, terminalWidth int, color bool) (string, error)` renders box-drawing tables with stable column order and width-aware alignment.
- `ListInterfaces(ctx context.Context, ubus UbusClient) ([]Interface, error)` parses `network.interface dump`; invalid or unavailable data is an error.
- Commands: `vrouterctl interface list` and `vrouterctl system status`; formats `table`, `json`, and `csv`.

- [ ] **Step 1: Write the named tests from Review Focus**, plus `TestRenderJSONAndCSVHaveStableColumns` and `TestRenderColorsHealthyWarningAndErrorStates`.
- [ ] **Step 2: Run** `go test ./...` from `vrouter-feed/vrouter-cli`; expect failures for missing implementations.
- [ ] **Step 3: Implement the CLI** using Go's standard JSON/CSV libraries and the documented ubus data contract. Keep terminal formatting separate from data collection; never return a success-shaped empty result on command failure.
- [ ] **Step 4: Run** `go test ./...` and `go vet ./...`; expect PASS with no ANSI in JSON, CSV, or redirected output.
- [ ] **Step 5: Build the OpenWrt package** for the selected x86/64 target and verify the binary runs in QEMU.
- [ ] **Step 6: Commit** `feat: add localized router status CLI`.

### Task 4: Add LuCI status integration and English/Indonesian translations

**Files:**
- Create: `vrouter-feed/luci-app-vrouter/Makefile`
- Create: `vrouter-feed/luci-app-vrouter/htdocs/luci-static/resources/view/vrouter/status.js`
- Create: `vrouter-feed/luci-app-vrouter/po/en/vrouter.po`
- Create: `vrouter-feed/luci-app-vrouter/po/id/vrouter.po`
- Create: `tests/luci/test_translations.py`

**Interfaces:**
- Register a V-Router status page in LuCI; reuse existing LuCI pages for network configuration.
- The status view reads only supported ubus status APIs and links to the existing interface, firewall, Wi-Fi, and system pages.
- Every user-visible product string has an English source and Indonesian translation; English is the fallback.

- [ ] **Step 1: Write failing checks** `test_all_messages_have_en_and_id`, `test_luci_js_uses_translatable_strings`, and `test_translation_keys_are_unique`.
- [ ] **Step 2: Run** `python -m pytest tests/luci/test_translations.py -v`; expect missing app/catalog failures.
- [ ] **Step 3: Implement** the status-only LuCI app and both catalogs; preserve existing LuCI workflows for configuration.
- [ ] **Step 4: Run** translation checks and OpenWrt package lint/build; expect PASS and no untranslated product strings.
- [ ] **Step 5: Commit** `feat: add bilingual V-Router LuCI status page`.

### Task 5: Integrate optional router features and secure update behavior

**Files:**
- Modify: `config/x86-64.diffconfig`
- Modify: `vrouter-feed/vrouter-base/Makefile`
- Create: `tests/config/test_feature_packages.py`
- Create: `tests/qemu/test_network_smoke.py`
- Create: `tests/qemu/test_updates.py`

**Interfaces:**
- Select release-matched packages for VLAN, Wi-Fi AP support, VPN, multi-WAN, SQM, monitoring, logs, alerts, and secure updates.
- Keep feature configuration declarative and separately testable; do not add enterprise HA/802.1X/fleet-management claims to this release.
- Update and rollback artifacts must be versioned and recoverable; no background update may bypass validation or rollback checks.

- [ ] **Step 1: Write tests** `test_enabled_features_resolve_to_release_packages`, `test_qemu_network_services_start`, `test_multiwan_failover_restores_default_route`, and `test_failed_update_preserves_previous_bootable_image`.
- [ ] **Step 2: Run** focused package-config tests; confirm the selected symbols/packages are not yet present.
- [ ] **Step 3: Add only release-matched packages and defaults**; document any package that requires a supported physical AP or hardware offload.
- [ ] **Step 4: Run** package tests and QEMU smoke tests; expect healthy service status, correct route/firewall behavior, and successful rollback.
- [ ] **Step 5: Commit** `feat: integrate tested router services and recovery`.

### Task 6: Add CI, performance qualification, and release gates

**Files:**
- Create: `.github/workflows/ci.yml`
- Create: `tests/qemu/upgrade_test.py`
- Create: `docs/testing/performance.md`
- Create: `docs/release/checklist.md`

**Interfaces:**
- CI uses the same pinned container image, OpenWrt commit, feed pins, and x86/64 config as local builds.
- Performance results record CPU/NIC/AP models, firmware/feed commits, MTU, traffic mix, connection count, latency, throughput, and thermal conditions.
- Physical release qualification requires an approved device matrix, recovery instructions, signed image verification, and upgrade/rollback results.

- [ ] **Step 1: Add a failing CI smoke check** that rejects unpinned feed refs, host-global dependency instructions, absent locale entries, and unsupported release configs.
- [ ] **Step 2: Run** the smoke check locally; expect it to identify missing workflow and release documentation.
- [ ] **Step 3: Implement** CI build, Go tests, translation/config checks, QEMU boot/upgrade tests, and artifact checksum generation.
- [ ] **Step 4: Run** the complete workflow locally and require clean x86/64 image boot before enabling release jobs.
- [ ] **Step 5: Add hardware performance and release checklists**; keep the provisional ≥2 Gbit/s NAT and ≥500 Mbit/s WireGuard goals explicitly hardware-qualified.
- [ ] **Step 6: Commit** `ci: gate router releases on reproducible integration tests`.

## Execution Gates

- Owner confirmed the first-release scope and deferred enterprise HA, RADIUS/802.1X, and fleet management on 2026-10-28.
- Before buying hardware, confirm exact gateway and AP SKUs against OpenWrt 25.12.6 support, the Indonesia regulatory domain, NIC/Wi-Fi drivers, flash/RAM requirements, and recovery path.
- Before a production release, verify the official OpenWrt signing-key fingerprint, license obligations, threat model, update-signing process, and device-specific rollback behavior.
- If an implementation test finds a V-Router defect, add a failing regression test, fix it in the V-Router layer, rerun the focused test and impacted suite, and report any upstream issue separately.
