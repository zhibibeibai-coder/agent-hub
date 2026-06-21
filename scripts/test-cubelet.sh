#!/bin/bash
export CUBE_SANDBOX_NODE_IP=192.168.52.84
timeout 10 /usr/local/services/cubetoolbox/Cubelet/bin/cubelet \
  --config /usr/local/services/cubetoolbox/Cubelet/config/config.toml \
  --dynamic-conf-path /usr/local/services/cubetoolbox/Cubelet/dynamicconf/conf.yaml \
  2>&1
echo "EXIT CODE: $?"
