#!/bin/bash
# Restore cubecow and create required directories
CUBELET_CFG="/usr/local/services/cubetoolbox/Cubelet/config/config.toml"

# Change back to cubecow
sed -i 's/storage_backend = "ext4"/storage_backend = "cubecow"/' "$CUBELET_CFG"

# Create cubecow directories
mkdir -p /data/cubelet/storage/cubecow-reflink
mkdir -p /data/log/cubecow

# Check if reflink is supported
echo "=== filesystem info ==="
df -T /data/cubelet/storage/ 2>&1
echo "=== reflink test ==="
touch /data/cubelet/storage/testfile 2>&1
cp --reflink=always /data/cubelet/storage/testfile /data/cubelet/storage/testfile2 2>&1
rm -f /data/cubelet/storage/testfile /data/cubelet/storage/testfile2

# Try running cubelet
echo "=== trying cubelet ==="
/usr/local/services/cubetoolbox/Cubelet/bin/cubelet \
  --config /usr/local/services/cubetoolbox/Cubelet/config/config.toml \
  --dynamic-conf-path /usr/local/services/cubetoolbox/Cubelet/dynamicconf/conf.yaml \
  2>&1 | head -5
