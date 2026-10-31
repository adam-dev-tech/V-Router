# SPDX-License-Identifier: Apache-2.0
# Copyright (C) 2026 Adam

include $(TOPDIR)/rules.mk

PKG_NAME:=luci-app-vrouter
PKG_RELEASE:=1

PKG_MAINTAINER:=Adam
PKG_LICENSE:=Apache-2.0

LUCI_TITLE:=LuCI support for V-Router
LUCI_DEPENDS:=+luci-base

include $(TOPDIR)/feeds/luci/luci.mk

# call BuildPackage - OpenWrt buildroot signature
$(eval $(call BuildPackage,luci-app-vrouter))
