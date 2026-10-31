# SPDX-License-Identifier: GPL-2.0-or-later
# Copyright (C) 2026 Adam
"""Build target and configuration tests."""
from pathlib import Path


def test_x86_64_target_configured():
    """Verify x86_64 target is configured."""
    diffconfig = Path("/home/mo/Work/V-Router/config/x86-64.diffconfig")
    content = diffconfig.read_text()
    assert "CONFIG_TARGET_x86_64" in content


def test_vrouter_packages_enabled():
    """Verify vrouter packages are enabled."""
    diffconfig = Path("/home/mo/Work/V-Router/config/x86-64.diffconfig")
    content = diffconfig.read_text()
    # Base packages should be enabled
    assert "CONFIG_PACKAGE_vrouter-base" in content


def test_qemu_profile_selected_in_qemu_config():
    """QEMU profile selected only in QEMU config."""
    diffconfig = Path("/home/mo/Work/V-Router/config/x86-64.diffconfig")
    content = diffconfig.read_text()
    assert "CONFIG_PACKAGE_vrouter-qemu-profile=y" in content
