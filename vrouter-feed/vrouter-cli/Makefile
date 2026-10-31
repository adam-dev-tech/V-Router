# SPDX-License-Identifier: GPL-2.0-or-later
# Copyright (C) 2026 Adam

include $(TOPDIR)/rules.mk

PKG_NAME:=vrouter-cli
PKG_VERSION:=1
PKG_RELEASE:=1
PKG_LICENSE:=GPL-2.0-or-later
PKG_MAINTAINER:=Adam

PKG_BUILD_DIR:=$(BUILD_DIR)/$(PKG_NAME)-$(PKG_VERSION)

include $(INCLUDE_DIR)/package.mk

define Package/vrouter-cli
  SECTION:=vrouter
  CATEGORY:=V-Router
  TITLE:=V-Router CLI tool
  DEPENDS:=+golang
endef

define Package/vrouter-cli/description
  V-Router CLI with table/JSON/CSV output
endef

define Build/Prepare
	mkdir -p $(PKG_BUILD_DIR)
	$(CP) ./src $(PKG_BUILD_DIR)/
endef

define Build/Compile
	( cd $(PKG_BUILD_DIR)/src && \
		GOOS=linux GOARCH=$(GOARCH) $(STAGING_DIR_HOST)/bin/go build -o $(PKG_BUILD_DIR)/vrouterctl . )
endef

define Package/vrouter-cli/install
	$(INSTALL_DIR) $(1)/usr/bin
	$(INSTALL_BIN) $(PKG_BUILD_DIR)/vrouterctl $(1)/usr/bin/vrouterctl
endef

$(eval $(call BuildPackage,vrouter-cli))
