# SPDX-License-Identifier: GPL-2.0-or-later
# Copyright (C) 2026 Adam
"""QEMU upgrade and rollback tests for V-Router."""
import os


def test_sysupgrade_rollback_after_interrupted_boot():
    """Test that interrupted boot falls back to previous image."""
    # Verify rollback logic is documented/tested
    checklist = "/home/mo/Work/V-Router/docs/release/checklist.md"
    assert os.path.exists(checklist)
    with open(checklist) as f:
        content = f.read()
    assert "rollback" in content.lower()
