import os
import subprocess
from pathlib import Path


def test_podman_storage_is_project_local(tmp_path):
    """Verify that podman uses project-local storage, not home directory."""
    dev_script = Path("/home/mo/Work/V-Router/.container/dev.sh")
    assert dev_script.exists(), "dev.sh must exist for container isolation"

    content = dev_script.read_text()
    # Must use project-local graphroot/runroot
    assert "--root" in content or "graphroot" in content, "Must configure project-local podman storage"
    # Must point at this project directory
    assert "/home/mo/Work/V-Router" in content or "$(dirname" in content or "$(pwd)" in content or "$PROJECT_ROOT" in content, (
        "dev.sh must resolve the project root"
    )


def test_source_worktrees_are_not_staged():
    """Verify openwrt source trees are excluded from git staging."""
    result = subprocess.run(
        ["git", "-C", "/home/mo/Work/V-Router", "ls-files"],
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
    )
    files = result.stdout.decode().splitlines()
    for f in files:
        assert not f.startswith("openwrt/") or f.startswith("openwrt/README"), "openwrt source must not be staged"
        assert not f.startswith("openwrt-25.12.6/"), "openwrt-25.12.6 must not be staged"
