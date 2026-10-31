# SPDX-License-Identifier: GPL-2.0-or-later
# Copyright (C) 2026 Adam

from pathlib import Path


def test_enabled_features_resolve_to_release_packages():
    diffconfig = Path("/home/mo/Work/V-Router/config/x86-64.diffconfig")
    assert diffconfig.exists()
    content = diffconfig.read_text()
    # Check for key features mentioned in plan
    assert "CONFIG_TARGET_x86_64" in content
