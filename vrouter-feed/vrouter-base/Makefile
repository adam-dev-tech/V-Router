# SPDX-License-Identifier: GPL-2.0-or-later
# Copyright (C) 2026 Adam

include $(TOPDIR)/rules.mk

PKG_NAME:=vrouter
PKG_VERSION:=0.1.0
PKG_RELEASE:=1
PKG_LICENSE:=GPL-2.0-or-later
PKG_MAINTAINER:=Adam

include $(INCLUDE_DIR)/package.mk

define Package/vrouter-base
  SECTION:=base
  CATEGORY:=V-Router
  TITLE:=V-Router base services
  DEPENDS:=+netifd +firewall4 +dnsmasq +odhcpd-ipv6only
endef

define Package/vrouter-base/description
 V-Router service dependencies and product identification.
endef

Build/Compile=

define Package/vrouter-base/install
	$(INSTALL_DIR) $(1)/etc/vrouter
	printf '%s\n' 'V-Router 0.1.0' > $(1)/etc/vrouter/product
endef

$(eval $(call BuildPackage,vrouter-base))

define Package/vrouter-qemu-profile
  SECTION:=base
  CATEGORY:=V-Router
  TITLE:=QEMU-only V-Router network profile
  DEPENDS:=+vrouter-base
endef

define Package/vrouter-qemu-profile/description
 Explicit eth0 WAN and eth1 LAN mapping for QEMU tests only.
endef

define Package/vrouter-qemu-profile/conffiles
/etc/config/network
endef

define Package/vrouter-qemu-profile/install
	$(INSTALL_DIR) $(1)/etc/config
	$(INSTALL_CONF) ./files/etc/config/network.qemu $(1)/etc/config/network
endef

$(eval $(call BuildPackage,vrouter-qemu-profile))
