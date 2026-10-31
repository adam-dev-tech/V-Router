<!-- SPDX-License-Identifier: GPL-2.0-or-later -->
<!-- Copyright (C) 2026 Adam -->

# Copyright and Licensing Review

**Status: first-party license mapping recorded; third-party and history review remain open.** This is not a legal opinion or a declaration that the repository is cleared for release. Copyright belongs to the relevant authors or rights holders. A public GitHub repository does not remove the need to identify those rights and follow the applicable licenses.

## Current findings

The following items still need attention before publishing or distributing firmware:

The project owner confirms that Git author `MO` is them and requests `Adam` as the V-Router attribution name. This applies only to their original contributions; it does not change ownership or license terms for OpenWrt or other third-party material.

| Area | Current finding | Action before release |
| --- | --- | --- |
| Root `LICENSE` | Now contains the complete, unmodified GPL version 2 text; V-Router code and docs marked `GPL-2.0-or-later` use that text. | Preserve the file unmodified and keep SPDX identifiers accurate. |
| V-Router base and CLI | Both package recipes declare `GPL-2.0-or-later`; source files identify Adam and the SPDX license. | Preserve these declarations for Adam's original work; preserve any future contributor's rights and notices. |
| LuCI package | The package declares `Apache-2.0`; the full license text is included with the package and its source files carry SPDX notices. | Preserve Apache terms and third-party notices for any future contributions or copied material. |
| Generated container storage | More than 20,000 files under `.container` were tracked. They are now removed from the working Git index, and ignore rules were added; local files remain on disk. Earlier commits in this repository may still contain the data. | Before public upload, review the full commit history and purge these generated layers/dependencies from history if that history will be published. |
| `resources/gnupg` | Generated keyring and trust database files were tracked. They are now removed from the working Git index; local files remain on disk. Earlier commits may still contain them. | Review the full commit history and remove the local trust database from any history that will be published. Keep only intentionally approved public key material. |
| `.worktrees/implementation` | The main repository contains a gitlink to a commit, but no `.gitmodules` file identifies its source. The linked worktree also has uncommitted changes. | Before publishing, decide whether this gitlink belongs in the public repository. Include any intended source in a normal tracked path or configure a real submodule with a public URL and complete history. |
| OpenWrt and package feeds | The firmware build includes upstream and third-party components under different licenses. | Generate a manifest from the exact build and preserve each component's applicable notices and corresponding source. |

The detailed investigation and primary-source links are in [the copyright/licensing research report](research/copyright-licensing-sources.md).

## Copyright-safe documentation practices

The V-Router guides in this repository are written as original descriptions of this project. They refer to OpenWrt and to Cisco/MikroTik only to identify compatibility or interface inspiration. They do not reproduce vendor manuals, product screenshots, logos, or proprietary command references. Before adding any external image, diagram, code sample, translation, or copied text, record its source and license and confirm that redistribution is permitted.

Brand and trademark questions are separate from software copyright. Use vendor names only where needed to describe compatibility or inspiration, do not use vendor logos, and do not imply that V-Router is endorsed by or affiliated with those companies.

## Before a public GitHub release

1. Preserve the selected grants: GPL-2.0-or-later for V-Router core, CLI, and original docs; Apache-2.0 for the LuCI component. Keep future contributions under the matching component terms.
2. The complete GPLv2 and Apache-2.0 texts and source notices are now included. Preserve them and each upstream notice.
3. Generated container layers and local GnuPG databases are removed from the current index, but older commits may still contain them. Review and purge the history that will be published. Keep local build outputs, private keys, local trust databases, and installed third-party skills out of the public tree; `.gitignore` does not remove already tracked history.
4. Resolve the `.worktrees/implementation` gitlink before publishing, and verify the public source tree includes all intended source.
5. Inventory every component in each firmware image, including packages, libraries, kernel modules, and build/install materials. Include required notices and provide corresponding source for distributed binaries as required by the applicable licenses.
6. Keep a release manifest linking each image to its exact source revision, feed pins, package list, configuration, notices, and corresponding source.
7. Review plugins separately once their source, packaging, signing, permissions, and update rules are designed. A plugin catalog can introduce additional copyrighted code and license obligations.

OpenWrt explains that the build environment and many components use GPLv2 while distribution images contain packages under varied licenses; each package's source and license must be checked. See the [OpenWrt license information](https://openwrt.org/license) and [OpenWrt general FAQ](https://openwrt.org/faq/general). The [GNU GPL FAQ](https://www.gnu.org/licenses/gpl-faq.en.html) explains source, notices, and redistribution responsibilities. SPDX provides the canonical license texts and identifiers for [GPL-2.0-or-later](https://spdx.org/licenses/GPL-2.0-or-later.html) and [Apache-2.0](https://spdx.org/licenses/Apache-2.0.html).

## Release decision

The V-Router-authored component license mapping is now recorded. This does not clear third-party source or the full Git history. Before public release, review the gitlink at `.worktrees/implementation`, remove generated container artifacts from any published history, verify the source provenance, and create a package/license manifest for each firmware image. For a legal conclusion about distribution, obtain review from a qualified lawyer familiar with the relevant jurisdictions and actual contributor history.
