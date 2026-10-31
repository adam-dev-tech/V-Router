<!-- SPDX-License-Identifier: GPL-2.0-or-later -->
<!-- Copyright (C) 2026 Adam -->

# V-Router User Guide

**Status: design draft.** This guide records the intended user experience. The interactive shell, most commands, and several router features described here are not implemented in the current prototype. Do not treat these examples as executable instructions for a live router.

## 1. What V-Router is

V-Router is planned as a router appliance built on OpenWrt/Linux. OpenWrt provides the operating system and networking services; V-Router adds a branded administration experience. The planned first target is x86/64 in QEMU. Physical gateway and access-point models have not been selected.

The first release is intended to cover interface and IP setup, VLANs, firewall/NAT, DHCP/DNS, Wi-Fi through a supported access point, VPN, QoS/SQM, multi-WAN, monitoring, logs, alerts, and updates with recovery. These are planned capabilities until implementation and release tests confirm them.

## 2. Administration interfaces

The planned product has two interfaces:

- **V-Router CLI:** An English-only, Cisco/MikroTik-inspired command shell, available through SSH and the device console.
- **LuCI web interface:** Supports English and Indonesian. LuCI remains available for web-based administration.

The shell is intended to start directly after login. It uses OpenWrt accounts. Normal users start in read-only user mode. An account with administrator privileges can enter privileged mode with `enable`. Administrators can run `linux-shell` for advanced troubleshooting; exiting the Linux shell returns to the V-Router CLI.

## 3. CLI modes

The proposed prompts and mode transitions are:

| Mode | Example prompt | Purpose |
| --- | --- | --- |
| User | `V-Router>` | Read status and run diagnostics |
| Privileged | `V-Router#` | Administrator operations |
| Configuration | `V-Router(config)#` | Stage configuration changes |
| Interface configuration | `V-Router(config-if)#` | Configure one interface |

Use `enable` to enter privileged mode, `configure` to enter configuration mode, `exit` to go back one level, and `end` to return from configuration mode to privileged mode. Feature-specific submodes are planned for the router areas supported by the CLI.

## 4. Command style

The planned command words are plain English and stay the same regardless of LuCI language:

| Command | Purpose |
| --- | --- |
| `show` | View status or configuration |
| `set` | Change a setting |
| `add` | Create an item |
| `delete` | Remove an item |
| `enable` / `disable` | Turn a feature on or off |
| `apply` | Validate and activate staged changes |
| `save` | Persist applied changes across reboot |
| `discard` | Clear staged changes without changing the running router |
| `rollback` | Restore the last saved configuration |
| `confirm` | Keep a network change during its safety timer |

Read-only user-mode diagnostics are planned to include `show`, `ping`, `traceroute`, and DNS `lookup`. Configuration output hides passwords and keys by default. Revealing a secret requires an explicit privileged command.

### Example: inspect network interfaces

**Design draft; not currently executable.**

```text
V-Router> show interfaces

┌──────────┬────────┬───────────────┐
│ INTERFACE│ STATUS │ IPv4 ADDRESS  │
├──────────┼────────┼───────────────┤
│ wan      │ UP     │ 203.0.113.10  │
│ lan      │ UP     │ 192.168.1.1   │
└──────────┴────────┴───────────────┘
```

Interactive output is planned to use readable tables, cyan headings, green healthy states, yellow warnings, and red failures. Long values wrap to the terminal width. Long output pages one screen at a time. Colors are disabled for redirected output and whenever `NO_COLOR` is set. JSON and CSV output are planned for automation.

### Example: stage and apply an interface change

**Design draft; command grammar and hardware behavior must be implemented and validated.**

```text
V-Router> enable
V-Router# configure
V-Router(config)# interface wan
V-Router(config-if)# set address dhcp
V-Router(config-if)# apply
Network change applied. Confirm within 2 minutes to keep it.
V-Router(config-if)# confirm
V-Router(config-if)# save
Configuration saved.
V-Router(config-if)# end
V-Router#
```

The intended workflow stages edits first. `apply` validates before changing services. If validation or activation fails, the running configuration should remain active and the CLI should explain the error. Network-affecting changes start a two-minute confirmation timer; without `confirm`, V-Router should restore the previous configuration. `save` makes the applied configuration persistent. Applied but unsaved changes are intended to revert to the last saved configuration after reboot.

Multiple commands may be separated with semicolons. A command sequence stops at the first failure and reports which command failed. `help`, contextual `?`, tab completion, unambiguous command abbreviations, and session-only command history are planned. Commands containing secrets should not be stored in history.

## 5. Current command-line prototype

The current Go source advertises these commands:

```text
vrouterctl interface list
vrouterctl system status
```

It also contains table, JSON, and CSV output paths. The current ubus client is a stub, and system-status values are placeholders, so the output is not reliable router telemetry yet. The mode-based shell described above is a future design, not the current `vrouterctl` behavior.

## 6. Plugins

An optional plugin system is planned so users can browse and download plugins. The catalog source, plugin format, compatibility rules, signing/trust model, permissions, installation, updates, and removal behavior have not been specified. Do not install third-party plugins in this prototype.

## 7. Hardware and safety

The current target is QEMU on x86/64. Exact physical gateway and Wi-Fi access-point models remain undecided, and there is no supported hardware matrix. Do not flash the current QCOW2 development artifact to hardware. A release needs device-specific image validation, recovery instructions, signed-image checks, and tested upgrade/rollback behavior.
