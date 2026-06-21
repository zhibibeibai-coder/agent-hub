#!/bin/bash
# Fix storage backend - cubecow not installed, use ext4
CUBELET_CFG="/usr/local/services/cubetoolbox/Cubelet/config/config.toml"
sed -i 's/storage_backend = "cubecow"/storage_backend = "ext4"/' "$CUBELET_CFG"
echo "Changed storage_backend to ext4"

# Also create missing snapshot spec
mkdir -p /usr/local/services/cubetoolbox/cube-snapshot
echo '[]' > /usr/local/services/cubetoolbox/cube-snapshot/spec.json
echo "Created empty snapshot spec"

# Restart cubelet
systemctl restart cube-sandbox-cubelet
sleep 5
echo "=== cubelet status ==="
systemctl is-active cube-sandbox-cubelet
journalctl -u cube-sandbox-cubelet --no-pager -n 5 2>&1 | grep -v "Ignoring unknown"
