#!/bin/bash
# Create an XFS loopback device on ext4 for CubeSandbox
# WSL2 rootfs is ext4; CubeSandbox requires XFS for CoW snapshots.
# This creates a sparse file, formats it as XFS, and mounts it.

set -euo pipefail

XFS_FILE="/data/cubesandbox-xfs.img"
MOUNT_POINT="/data/cubelet"
SIZE_GB="${1:-50}" # default 50GB for agent workloads

echo "=== Setup XFS Loopback for CubeSandbox ==="
echo "  Mount point: ${MOUNT_POINT}"
echo "  Image size:  ${SIZE_GB}GB"
echo ""

# Create /data if it doesn't exist
mkdir -p /data

# Check if already mounted
if mountpoint -q "${MOUNT_POINT}" 2>/dev/null; then
    echo "[OK] ${MOUNT_POINT} already mounted"
    df -h "${MOUNT_POINT}"
    exit 0
fi

# Install xfs tools if missing
if ! command -v mkfs.xfs &>/dev/null; then
    echo "[INFO] Installing xfsprogs..."
    apt-get update -qq && apt-get install -y -qq xfsprogs > /dev/null 2>&1
fi

# Create sparse image file
if [ ! -f "${XFS_FILE}" ]; then
    echo "[INFO] Creating ${SIZE_GB}GB sparse XFS image at ${XFS_FILE}..."
    truncate -s "${SIZE_GB}G" "${XFS_FILE}"
    mkfs.xfs -f "${XFS_FILE}" > /dev/null 2>&1
    echo "[OK] XFS filesystem created"
else
    echo "[OK] ${XFS_FILE} already exists"
fi

# Create mount point
mkdir -p "${MOUNT_POINT}"

# Mount
mount -o loop,pquota "${XFS_FILE}" "${MOUNT_POINT}"
echo "[OK] Mounted at ${MOUNT_POINT}"

# Make mount persistent across reboots
if ! grep -q "${XFS_FILE}" /etc/fstab; then
    echo "${XFS_FILE} ${MOUNT_POINT} xfs loop,pquota,defaults 0 0" >> /etc/fstab
    echo "[OK] Added to /etc/fstab"
fi

echo ""
echo "=== Done ==="
df -h "${MOUNT_POINT}"
echo ""
echo "Now re-run the CubeSandbox installer:"
echo "  sudo bash scripts/install-cubesandbox-wsl2.sh"
