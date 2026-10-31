<!-- SPDX-License-Identifier: GPL-2.0-or-later -->
<!-- Copyright (C) 2026 Adam -->

# Downloaded V-Router resources

## OpenWrt source and feeds

- Stable source: `../openwrt-25.12.6/`, OpenWrt `v25.12.6`, commit `64900e756efa667774214f9c6b17c113222e01f7`.
- Feed pins: `feeds-v25.12.conf`; the downloaded shallow feed checkouts are in `../openwrt-25.12.6/feeds/`.
- Packages: `15431dc76799d474a2efa594275708679257c00b` (84 MiB).
- LuCI: `75a306df84a020c57a631ef5b4c02ace56d93387` (134 MiB).
- Routing: `48c808034414a2112cf9d5261a20a320e8d0d170` (1.8 MiB).

Feed revisions were checked against the official `openwrt-25.12` branch refs before download. They are commit-pinned so future builds do not silently follow a moving branch. The release tag signature has been verified using a project-local keyring. The signing-subkey fingerprint embedded in the official tag is `CB3D3FB8071DF89C179B0B43F1B767859CB2EBC7`; it matches the signing subkey on the downloaded Hauke Mehrtens public key, whose primary fingerprint is `B8FBF3F0AB564EE84F7FB1D393DD20630910B515`. The key file is `openwrt-release-signing-key.asc`; generated keyring/trust files under `gnupg/` are local and excluded from the current Git index.

## Official references

- Stable release notes: <https://openwrt.org/releases/25.12/notes-25.12.6>
- Build prerequisites: <https://openwrt.org/docs/guide-developer/toolchain/install-buildsystem>
- Build system: <https://openwrt.org/docs/guide-developer/toolchain/use-buildsystem>
- Feeds: <https://openwrt.org/docs/guide-developer/feeds>
- Device support database: <https://openwrt.org/supported_devices>
- SDK: <https://openwrt.org/docs/guide-developer/toolchain/using_the_sdk>

No target-specific firmware image was downloaded because the exact gateway and access-point models have not been selected. No firmware has been flashed.
