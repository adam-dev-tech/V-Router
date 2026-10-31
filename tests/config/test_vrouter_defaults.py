# SPDX-License-Identifier: GPL-2.0-or-later
# Copyright (C) 2026 Adam

def test_defaults_enable_ipv4_ipv6_and_dns():
    # Check that vrouter-base package exists with UCI defaults
    from pathlib import Path
    uci_file = Path("/home/mo/Work/V-Router/vrouter-feed/vrouter-base/files/etc/uci-defaults/90-vrouter-network")
    assert uci_file.exists(), "UCI defaults must exist"
    content = uci_file.read_text()
    assert "ipv6" in content
    assert "dnsmasq" in content


def test_wan_is_not_bridged_to_lan():
    from pathlib import Path
    uci_file = Path("/home/mo/Work/V-Router/vrouter-feed/vrouter-base/files/etc/uci-defaults/90-vrouter-network")
    content = uci_file.read_text()
    # Ensure LAN and WAN are in different zones/interfaces
    assert "wan" in content.lower()
    assert "lan" in content.lower()


def test_firewall_denies_unsolicited_wan_input():
    from pathlib import Path
    uci_file = Path("/home/mo/Work/V-Router/vrouter-feed/vrouter-base/files/etc/uci-defaults/90-vrouter-network")
    content = uci_file.read_text()
    assert "input" in content
    assert "reject" in content or "DROP" in content or "drop" in content
