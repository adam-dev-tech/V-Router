#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-2.0-or-later
# Copyright (C) 2026 Adam
# V-Router rootless Podman build wrapper.

set -e

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PODMAN_ROOT="${PROJECT_ROOT}/.podman"
GRAPHROOT="${PODMAN_ROOT}/graphroot"
RUNROOT="${PODMAN_ROOT}/runroot"

mkdir -p "${GRAPHROOT}" "${RUNROOT}"

IMAGE_NAME="vrouter-builder"

if ! podman image exists "${IMAGE_NAME}"; then
    podman build \
        --root "${GRAPHROOT}" \
        --runroot "${RUNROOT}" \
        -t "${IMAGE_NAME}" \
        -f "${PROJECT_ROOT}/.container/Containerfile" \
        "${PROJECT_ROOT}/.container"
fi

podman run --rm \
    --root "${GRAPHROOT}" \
    --runroot "${RUNROOT}" \
    --userns=keep-id \
    -v "${PROJECT_ROOT}:/workspace" \
    -w /workspace \
    "${IMAGE_NAME}" \
    "$@"
