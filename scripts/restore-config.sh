#!/bin/bash
# Reinstall CubeSandbox to get fresh config
# First stop all services
systemctl stop cube-sandbox-cubelet cube-sandbox-cubemaster cube-sandbox-cube-api cube-sandbox-cube-proxy cube-sandbox-webui 2>/dev/null

# Re-download and extract fresh config
cd /tmp
curl -sL https://cnb.cool/CubeSandbox/CubeSandbox/-/releases/download/v0.3.0/cube-sandbox-one-click-a7b099d.tar.gz -o bundle.tar.gz
tar -xzf bundle.tar.gz
BUNDLE_DIR="cube-sandbox-one-click-a7b099d"

# Restore cubelet config
cp "${BUNDLE_DIR}/assets/package/Cubelet/config/config.toml" /usr/local/services/cubetoolbox/Cubelet/config/config.toml
echo "Restored cubelet config"

# Disable network-agent in fresh config
sed -i 's/enable_network_agent = true/enable_network_agent = false/' /usr/local/services/cubetoolbox/Cubelet/config/config.toml
echo "Disabled network-agent"

# Create missing directories
mkdir -p /usr/local/services/cubetoolbox/cube-snapshot
echo '[]' > /usr/local/services/cubetoolbox/cube-snapshot/spec.json
mkdir -p /data/cubelet/storage /data/log/cubecow

# Start services
systemctl start cube-sandbox-mysql cube-sandbox-redis cube-sandbox-coredns cube-sandbox-dns
sleep 5
systemctl start cube-sandbox-cubemaster
sleep 3
systemctl start cube-sandbox-cubelet
sleep 3
systemctl start cube-sandbox-cube-api cube-sandbox-cube-proxy cube-sandbox-webui
sleep 3

echo "=== status ==="
systemctl list-units "cube-sandbox*" --no-pager 2>&1 | grep -v network-agent
echo "=== health ==="
curl -s http://localhost:3000/health 2>&1
