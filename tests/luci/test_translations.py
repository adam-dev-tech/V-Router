# SPDX-License-Identifier: GPL-2.0-or-later
# Copyright (C) 2026 Adam

import os
from pathlib import Path


def test_all_messages_have_en_and_id():
    en_po = Path("/home/mo/Work/V-Router/vrouter-feed/luci-app-vrouter/po/en/vrouter.po")
    id_po = Path("/home/mo/Work/V-Router/vrouter-feed/luci-app-vrouter/po/id/vrouter.po")
    assert en_po.exists()
    assert id_po.exists()
    
    en_content = en_po.read_text()
    id_content = id_po.read_text()
    
    # Extract msgids (simple parsing)
    import re
    en_ids = re.findall(r'msgid "(.*?)"', en_content)
    id_ids = re.findall(r'msgid "(.*?)"', id_content)
    
    # Remove empty msgid
    en_ids = [x for x in en_ids if x]
    id_ids = [x for x in id_ids if x]
    
    assert len(en_ids) > 0
    assert len(id_ids) > 0
    # All non-empty translations should have both
    for msgid in en_ids:
        assert msgid in ' '.join(id_ids) or msgid in id_content


def test_luci_js_uses_translatable_strings():
    js_file = Path("/home/mo/Work/V-Router/vrouter-feed/luci-app-vrouter/htdocs/luci-static/resources/view/vrouter/status.js")
    assert js_file.exists()
    content = js_file.read_text()
    assert "_(" in content, "Must use translatable strings"


def test_translation_keys_are_unique():
    en_po = Path("/home/mo/Work/V-Router/vrouter-feed/luci-app-vrouter/po/en/vrouter.po")
    content = en_po.read_text()
    import re
    en_ids = re.findall(r'msgid "(.*?)"', content)
    en_ids = [x for x in en_ids if x]
    assert len(en_ids) == len(set(en_ids)), "Duplicate translation keys"
