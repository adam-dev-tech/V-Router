<!-- SPDX-License-Identifier: GPL-2.0-or-later -->
<!-- Copyright (C) 2026 Adam -->

# V-Router Build and CLI Planning Session

Updated: 2026-10-30

## Agreed project direction

- Proceed with the full six-task V-Router implementation plan and deliver a reproducible, QEMU-validated x86/64 image.
- Add an optional plugin system so users can browse and download plugins; details will be provided by the user later and must be designed before implementation.
- Preserve the existing workspace and implementation worktree changes; do not overwrite or clean them.
- Keep OpenWrt/Linux as the operating system foundation. Make the administrator-facing shell feel like a network appliance CLI inspired by Cisco and MikroTik.
- Use a hybrid Cisco/MikroTik command style, with user mode, privileged mode, configuration mode, and appropriate submodes.
- Organize configuration into hierarchical object submodes such as `interface wan`, with `exit` returning to the parent configuration mode.
- Use `enable` to enter privileged mode, `configure` to enter configuration mode, `exit` to move back one mode, and `end` to leave configuration mode for privileged mode.
- Keep user mode read-only for status and diagnostics; require administrator authorization for privileged mode, configuration, and the Linux-shell escape.
- Make read-only `show`, `ping`, `traceroute`, and DNS `lookup` commands available in user mode.
- Redact Wi-Fi passwords, VPN keys, and similar secrets in configuration display by default; require an explicit privileged command to reveal a secret.
- Provide commands to inspect staged, applied, and saved configuration, plus a diff showing changes between states.
- Provide `discard` to clear staged edits without changing the running configuration.
- Provide `rollback` to restore the last saved configuration after applied but unsaved changes.
- Use existing OpenWrt accounts and passwords for SSH and device-console logins; do not create a separate V-Router account store.
- `enable` checks the logged-in account's administrator privileges; no second password prompt for admins.
- `apply` activates staged changes; `save` persists them. Applied changes that are not saved revert to the last saved configuration after reboot.
- Before `apply` changes the router, validate the staged configuration. If validation or activation fails, keep the current working configuration active and show a clear error.
- For network-affecting `apply`, start a two-minute confirmation timer; require `confirm` if access still works, otherwise automatically restore the previous configuration.
- Render command results as organized, readable, colorful tables where applicable.
- Use colorful tables by default for interactive output, and retain JSON and CSV output options for automation; this follows the existing product plan and avoids trading away machine-readable output for negligible formatter savings.
- Use branded mode prompts such as `V-Router>`, `V-Router#`, `V-Router(config)#`, and `V-Router(config-if)#`; user approved the sample prompt/output style.
- Use human-friendly command verbs, including `apply` to activate staged configuration and `save` to persist it.
- Use consistent verbs: `show`, `set`, `add`, `delete`, `enable`, `disable`, `apply`, and `save`.
- Allow multiple commands on one line, separated by semicolons.
- Stop a semicolon-separated command sequence at the first error and report which command failed.
- Provide `help`, contextual `?`, and tab completion for command discovery.
- Allow unambiguous command abbreviations; report ambiguity and show matching choices when a short form matches more than one command.
- Keep command history for the current login session only and omit secret-bearing commands from history.
- Keep the CLI, shell, and console entirely in English. The LuCI web interface supports English and Indonesian.
- Sample output uses readable tables with cyan headings, green healthy states, yellow warnings, and red failures.
- Disable ANSI colors for redirected/non-TTY output and whenever `NO_COLOR` is set.
- Keep tables within terminal width and wrap long values rather than cutting them off.
- Page long output in interactive sessions; print all output directly when redirected.
- Make the V-Router shell available over both SSH and the device console.
- Open SSH and device-console logins directly in the V-Router CLI; allow privileged admins to enter Linux explicitly for advanced troubleshooting.
- Name the privileged escape command `linux-shell`; return to the V-Router CLI when the Linux shell exits.

## Confirmed CLI scope

The first-release shell should configure all planned router features: system/status, interfaces and IPv4/IPv6, VLANs, multi-WAN/failover, firewall/NAT, DHCP/DNS, Wi-Fi through the supported AP, VPN, QoS/SQM, monitoring/logs/alerts, and firmware updates/recovery. LuCI remains available for these features too.

## Plugin system (details pending)

Provide an optional plugin mechanism that lets users browse and download plugins. The user will provide further requirements later; do not choose the plugin source/catalog, installation method, trust model, or CLI/UI workflows until then.

## Design review

- CLI requirements approved by the user on 2026-10-30. The design is ready to guide implementation.

## Next steps when resuming

1. Inspect the current implementation plan and workspace state before making changes.
2. Incorporate the user's forthcoming plugin requirements before implementing the plugin system.
3. Implement and build the V-Router image, preserving existing workspace changes.

## Source documents

- Product requirements: `docs/superpowers/specs/v-router-product.md`
- Implementation sequence: `docs/superpowers/plans/2026-10-27-v-router-product.md`
