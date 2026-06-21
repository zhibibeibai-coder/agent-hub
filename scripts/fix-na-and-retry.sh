#!/bin/bash
# Disable network-agent in cubelet config
CUBELET_CFG="/usr/local/services/cubetoolbox/Cubelet/config/config.toml"
sed -i 's/enable_network_agent = true/enable_network_agent = false/' "$CUBELET_CFG"
echo "Disabled network-agent in cubelet config"

# Restart cubelet
systemctl restart cube-sandbox-cubelet
sleep 5
echo "Cubelet restarted"
systemctl is-active cube-sandbox-cubelet

# Check template status
for i in $(seq 1 12); do
  sleep 10
  STATUS=$(cubemastercli tpl list 2>/dev/null | grep tpl- | awk '{print $2}')
  echo "Attempt $i: $STATUS"
  if [ "$STATUS" = "READY" ] || [ "$STATUS" = "SUCCESS" ]; then
    echo "Template ready!"
    cubemastercli tpl list
    break
  fi
  if [ "$STATUS" = "FAILED" ] || [ "$STATUS" = "ERROR" ]; then
    echo "Template failed!"
    cubemastercli tpl list
    break
  fi
done
