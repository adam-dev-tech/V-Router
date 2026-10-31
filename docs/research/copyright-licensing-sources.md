<!-- SPDX-License-Identifier: GPL-2.0-or-later -->
<!-- Copyright (C) 2026 Adam -->

# Copyright and licensing review for a public V-Router release

**Scope:** repository snapshot reviewed on 2026-10-30. This is a source-based release checklist, not legal advice or a legal conclusion. Project maintainers should resolve the open questions below before publishing source, packages, firmware images, or other artifacts.

## What the repository currently says

- The root `LICENSE` now contains the complete, unmodified GPL version 2 text. V-Router base, CLI, and original project documentation use `GPL-2.0-or-later`, which distinguishes a v2-or-later grant from a v2-only grant. Sources: [SPDX GPL-2.0-or-later](https://spdx.org/licenses/GPL-2.0-or-later.html); [GNU GPL FAQ](https://www.gnu.org/licenses/gpl-faq.en.html).
- The LuCI application declares `Apache-2.0`; the package now includes the full Apache license text and its source files carry SPDX and attribution notices. The license's redistribution rules describe the applicable notice requirements: [Apache License 2.0, SPDX text](https://spdx.org/licenses/Apache-2.0.html).
- The project owner confirms that Git author `MO` is them and requests `Adam` as the V-Router attribution name. This applies to their original work only and does not change third-party ownership or license terms.
- First-party source files now carry component-level SPDX and copyright notices. Remaining review includes copied snippets/assets, future contributions, generated material in Git history, and the exact contents of each firmware image.

## OpenWrt and dependency boundary

OpenWrt states that its build environment is GPLv2 unless otherwise stated, while the distribution bundles many third-party applications and modules under varied licenses; those package sources determine the applicable license. It also points to the source archive for package sources: [OpenWrt license](https://openwrt.org/license), [Where is the OpenWrt source code?](https://openwrt.org/faq/where_is_the_source_code). OpenWrt package documentation describes packages as build outputs built from package source and Makefile metadata: [OpenWrt package policies](https://openwrt.org/docs/guide-developer/package-policies).

For a GitHub source-only publication, distinguish V-Router-authored code from OpenWrt/build-system code and third-party code. For a release that includes binaries or firmware, create a component inventory for everything actually shipped (including target packages, kernel/modules, bootloader/firmware components, build tools if redistributed, and libraries). The current package dependency declarations name `netifd`, `firewall4`, `dnsmasq`, `odhcpd-ipv6only`, `golang`, and `luci-base`; these names alone do not establish what will be present in a built image or its exact versions/licenses. Use the resolved build configuration, package manifests, source archives, and upstream license/copyright files to identify and review the exact contents. Keep third-party license texts and notices with the relevant source or distribution materials, and meet the terms of each license independently.

## GPL points relevant to release artifacts

GPLv2 distinguishes source redistribution from object/binary distribution. Its source definition includes the preferred form for modification; for executables, “complete source” includes the modules, interface definitions, and scripts controlling compilation and installation. When distributing object code, GPLv2 §3 describes the permitted source-delivery routes, including accompanying complete corresponding source or specified written-offer arrangements. For downloads, the FSF FAQ explains equivalent access; it also says a modified version’s corresponding source must be made available when the binary is distributed. See the [GPLv2 text reproduced by SPDX](https://spdx.org/licenses/GPL-2.0-or-later.html) and the [GNU GPL FAQ](https://www.gnu.org/licenses/gpl-faq.en.html).

For this project, preserve source and build/install scripts needed to reproduce any GPL-covered binaries being distributed; publish an identifiable source revision corresponding to each image/package release; retain license and warranty notices; mark modified upstream files and changes where the applicable license requires it; and make sure any redistribution channel provides the source access required by the applicable license. Do not treat a public GitHub repository by itself as proof that every shipped component’s corresponding source and notices have been handled.

## Pre-publication inventory and review

1. **Preserve project grants.** The owner selected GPL-2.0-or-later for V-Router core, CLI, and original docs, and Apache-2.0 for the LuCI app. Preserve those metadata, notices, and complete license texts; require future contributors to submit work under the relevant component license.
2. **Check repository contents.** Inventory vendored/copied code, snippets, fonts/icons/images, translations, documentation, templates, test fixtures, patches, generated files, scripts, and checked-in keys. Record origin, version, author/copyright holder, exact license, required notices, modifications, and redistribution permission. Generated container and GnuPG files were removed from the current index, but their earlier Git history still needs review. The standalone OpenWrt public signing key remains; verify its provenance and intended redistribution before release.
3. **Resolve build inputs.** Pin/record OpenWrt revision, feeds, package versions, and build configuration. Generate a per-release manifest from the actual image/package contents and reconcile it with upstream package metadata and source. Review each license and its obligations; “OpenWrt-based” does not give the whole image one license.
4. **Prepare notices and source availability.** Include complete license texts and required third-party notices/attributions. For any distributed binaries, provide corresponding source and build/install materials through a clear, durable route that satisfies each applicable license. Keep the source version tied to the binary release.
5. **Review branding and contribution rights.** Check third-party names, logos, trademarks, and documentation/media licenses separately from software licenses. Confirm contributors had authority to submit their work under the selected project terms, and document the project’s inbound contribution expectations.

## Primary references

- OpenWrt, [License](https://openwrt.org/license)
- OpenWrt, [Where is the OpenWrt source code?](https://openwrt.org/faq/where_is_the_source_code)
- OpenWrt, [Package policies](https://openwrt.org/docs/guide-developer/package-policies)
- GNU Project, [GNU GPL FAQ](https://www.gnu.org/licenses/gpl-faq.en.html)
- SPDX, [GPL-2.0-or-later](https://spdx.org/licenses/GPL-2.0-or-later.html)
- SPDX, [Apache-2.0](https://spdx.org/licenses/Apache-2.0.html)
