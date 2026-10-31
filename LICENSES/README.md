<!-- SPDX-License-Identifier: GPL-2.0-or-later -->
<!-- Copyright (C) 2026 Adam -->

# V-Router license map

V-Router components have separate license declarations:

| Component | License | License text / metadata |
| --- | --- | --- |
| V-Router base package | GPL-2.0-or-later | [`../LICENSE`](../LICENSE), package metadata in `vrouter-feed/vrouter-base/Makefile` |
| V-Router CLI | GPL-2.0-or-later | [`../LICENSE`](../LICENSE), package metadata in `vrouter-feed/vrouter-cli/Makefile` |
| Original V-Router project documentation and other first-party project files | GPL-2.0-or-later | [`../LICENSE`](../LICENSE); source files carry SPDX identifiers |
| V-Router LuCI application | Apache-2.0 | [`vrouter-feed/luci-app-vrouter/LICENSE`](../vrouter-feed/luci-app-vrouter/LICENSE), package metadata and SPDX identifiers |
| OpenWrt, feeds, and other third-party materials | Their respective licenses | See each upstream source and the release component manifest |

The root `LICENSE` contains the complete, unmodified GNU GPL version 2 text. V-Router files marked `GPL-2.0-or-later` are offered under version 2 or any later version. The Apache-2.0 declaration applies to the LuCI application component; it does not change the licenses of OpenWrt or other bundled packages.

This mapping covers Adam's original contributions. Preserve the license and copyright notices of other contributors and upstream components.
