<!-- SPDX-License-Identifier: GPL-2.0-or-later -->
<!-- Copyright (C) 2026 Adam -->

# V-Router Build and Development Guide

**Build status: not yet a verified clean-checkout procedure.** This guide records the pinned inputs and intended process, but a new contributor cannot yet follow it end to end from a fresh GitHub clone. The project-local build wrapper and source/bootstrap steps need to be completed and verified first.

## 1. Target and pinned inputs

The development target is OpenWrt `x86/64` in QEMU. The product plan pins:

| Component | Revision |
| --- | --- |
| OpenWrt | `v25.12.6`, commit `64900e756efa667774214f9c6b17c113222e01f7` |
| packages feed | `15431dc76799d474a2efa594275708679257c00b` |
| LuCI feed | `75a306df84a020c57a631ef5b4c02ace56d93387` |
| routing feed | `48c808034414a2112cf9d5261a20a320e8d0d170` |

The pins are recorded in [`resources/feeds-v25.12.conf`](../resources/feeds-v25.12.conf). Do not replace them with moving branches when preparing a reproducible release.

## 2. Intended clean build flow

The planned contributor workflow is:

1. Clone the V-Router repository and obtain the pinned OpenWrt source revision as a separate source tree.
2. Configure the OpenWrt feeds from `resources/feeds-v25.12.conf`, then add the local `vrouter-feed`.
3. Apply `config/x86-64.diffconfig` and generate the OpenWrt configuration with `make defconfig`.
4. Build through rootless Podman using storage under the project directory; keep host build dependencies and Podman image storage out of the default home-directory store.
5. Boot the generated image in QEMU and run the network and recovery checks before treating it as a usable image.

This sequence is a plan, not a verified command recipe. The current `.container/dev.sh` wrapper has an invalid final command, the clean-clone source bootstrap is not automated, and the container base image and package installation are not fully pinned. Do not rely on the wrapper for a public release build until those issues are corrected.

## 3. Current local artifacts

The repository contains a local development artifact at `build/out/vrouter-x86_64.qcow2`. It is an encrypted QCOW2 image and is not a release image. Its boot behavior, configuration, credentials, source correspondence, and distribution rights have not been established by this guide. Do not distribute it or install it on physical hardware.

The OpenWrt source trees and local build caches are excluded from a clean checkout. Their presence on a developer machine does not mean GitHub users can reproduce an image yet.

## 4. Before calling a build reproducible

- Make the bootstrap process create the same source trees and feed revisions from a clean checkout.
- Pin the builder image by immutable digest and pin its installed build dependencies.
- Ensure all image, cache, and Podman storage paths are project-local.
- Record the final OpenWrt configuration and package manifest with each image.
- Run automated boot, networking, update, and rollback checks in QEMU.
- Generate checksums and tie every binary release to its exact source revision and corresponding-source archive.
- Complete the copyright and license review in [`copyright-and-licensing.md`](copyright-and-licensing.md) before distributing images.

## 5. Useful source references

- [OpenWrt build system](https://openwrt.org/docs/guide-developer/toolchain/use-buildsystem)
- [OpenWrt feeds](https://openwrt.org/docs/guide-developer/feeds)
- [OpenWrt build prerequisites](https://openwrt.org/docs/guide-developer/toolchain/install-buildsystem)
- [Pinned release and project plan](superpowers/plans/2026-10-27-v-router-product.md)
