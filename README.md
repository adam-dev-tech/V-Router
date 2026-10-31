<div align="center">

# 🚀 V-Router

**An open-source, OpenWrt-based router for home & small-business networks**

Built with ❤️ on [OpenWrt 25.12.6](https://openwrt.org/releases/25.12/notes-25.12.6)

[![License: GPL v2](https://img.shields.io/badge/License-GPLv2-blue.svg)](LICENSE)
[![OpenWrt](https://img.shields.io/badge/OpenWrt-25.12.6-blueviolet)](https://openwrt.org/)
[![CI](https://img.shields.io/github/actions/workflow/status/adam-dev-tech/V-Router/ci.yml?branch=main&label=CI)](https://github.com/adam-dev-tech/V-Router/actions/workflows/ci.yml)
[![Tests](https://img.shields.io/badge/tests-17%20passing-brightgreen)]()
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-ff69b4)](https://github.com/adam-dev-tech/V-Router/pulls)
[![Made with ❤️](https://img.shields.io/badge/made%20with-❤️-red)]()

</div>

---

## ✨ What is V-Router?

V-Router turns upstream OpenWrt into a friendly, reproducible router product —
**without forking the kernel, networking stack, or package manager**.
All product code lives in a separate, cleanly-versioned package feed layered on top of pinned OpenWrt releases.

> 🧪 **Status:** heavy development / early release — suitable for testing and QEMU experimentation.
> Not yet advertised as production-ready (performance targets await hardware qualification).

## 🎁 Highlights

| Feature | Details |
|---|---|
| 🌍 **Dual IP stack** | Full IPv4 + IPv6 routing, DHCP/DNS, VLANs |
| 🛡️ **Safe defaults** | WAN denies unsolicited inbound traffic (firewall4/nftables) |
| 📊 **`vrouterctl` CLI** | Colorful box tables, `--output table\|json\|csv`, `NO_COLOR` friendly |
| 🖥️ **Bilingual LuCI** | English 🇬🇧 & Indonesian 🇮🇩 web UI (English fallback) |
| 🔒 **Reproducible builds** | Pinned OpenWrt commit + pinned feeds, rootless Podman isolation |
| 🧪 **Test-first** | Isolation, config, translation, and QEMU test suites |
| 📶 **Feature-ready** | Wi-Fi AP support, WireGuard VPN, SQM/QoS, multi-WAN, monitoring hooks |

## 🐘 What's in the box

```text
vrouter-feed/
├── vrouter-base/         # safe network defaults + QEMU profile
├── vrouter-cli/          # vrouterctl — Go CLI (table/json/csv, en 🇬🇧 / id 🇮🇩)
└── luci-app-vrouter/     # bilingual LuCI status page
```

## 🚀 Quick start

**Prerequisites:** Linux, [Podman](https://podman.io/) (rootless), Python 3, Git — no host packages installed beyond that.

```bash
git clone https://github.com/adam-dev-tech/V-Router.git
cd V-Router

# 1. Set up the isolated build container (project-local storage)
.container/dev.sh bash        # interactive shell with the OpenWrt build deps

# 2. Inside the container, build the x86/64 firmware with V-Router included
cd openwrt-25.12.6
./scripts/feeds update -a && ./scripts/feeds install -a
make defconfig
make -j4
```

Firmware lands in `openwrt-25.12.6/bin/targets/x86/64/`:

```text
openwrt-x86-64-generic-ext4-combined.img.gz      # ← for QEMU / real x86 hardware
openwrt-x86-64-generic-squashfs-combined.img.gz
```

## 🧰 Meet `vrouterctl`

```console
# vrouterctl interface list --output table

+-------------+---------+-------------------+
| Interface   | State   | Address           |
+-------------+=========+-------------------+
| wan         | ▉ up    | 203.0.113.10      |
+-------------+---------+-------------------+
| lan         | ▉ up    | 192.168.1.1/24    |
+-------------+---------+-------------------+

# Other formats & niceties
vrouterctl system status --output json
NO_COLOR=1 vrouterctl interface list     # plain output, always
```

- ✅ Cyan headers, green healthy / red failures / yellow warnings
- ✅ Aligned box tables even at narrow terminal widths
- ✅ Never leaks ANSI codes into JSON/CSV or redirected output

## 🗺️ Roadmap

- [x] Reproducible build layer (pinned OpenWrt + feeds, Podman isolation)
- [x] Safe network defaults package
- [x] Bilingual CLI + LuCI status page
- [x] x86/64 combined firmware images
- [ ] Real QEMU boot / smoke / upgrade-rollback test suite
- [ ] Hardware reference platform (2.5-GbE quad-port x86 gateway + Wi-Fi 6 AP)
- [ ] Signed releases & automated artifact publishing
- [ ] Performance qualification: ≥2 Gbit/s NAT, ≥500 Mbit/s WireGuard *(hardware-validated)*

## 🤝 Contributing

PRs and issues are very welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) — in short:

1. 🍴 Fork & branch
2. ✅ Add a regression test for every bug fix
3. 🚫 Don't patch OpenWrt core — keep fixes in the V-Router feed layer
4. 📬 Open a PR

## 🔐 Security

Found a vulnerability? Please open a private security advisory rather than a public issue — we take router security seriously.

## 📄 License

**GPL-2.0** — see [LICENSE](LICENSE).
V-Router is built on top of [OpenWrt](https://openwrt.org/), which is itself GPL-licensed, and uses the upstream `packages`, `luci`, and `routing` feeds, pinned to verified release commits.

<div align="center">
  <sub>⭐ Star the repo if you find it useful!</sub>
</div>
