#!/bin/bash
# SPDX-License-Identifier: GPL-2.0-or-later
# Copyright (C) 2026 Adam

# CI gate checks for V-Router
set -e

echo "Checking for unpinned feeds..."
if grep -E "^src-git" resources/feeds-v25.12.conf | grep -v "\^" | grep -v "^#"; then
    echo "ERROR: Unpinned feed found"
    exit 1
fi
echo "✓ Feeds are pinned"

echo "Checking for host package installation instructions..."
if grep -rn "apt install\|apt-get install" docs/ 2>/dev/null | grep -v ".git"; then
    echo "WARNING: Host install instructions found"
fi
echo "✓ Host dep check done"

echo "Checking translations..."
if [ ! -f "vrouter-feed/luci-app-vrouter/po/en/vrouter.po" ] || [ ! -f "vrouter-feed/luci-app-vrouter/po/id/vrouter.po" ]; then
    echo "ERROR: Missing translations"
    exit 1
fi
echo "✓ Translations present"

echo "All gates passed"
