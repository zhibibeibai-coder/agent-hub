#!/bin/bash
# Run cubelet directly to see output
export CUBE_SANDBOX_NODE_IP=192.168.52.84
/usr/local/services/cubetoolbox/Cubelet/bin/cubelet \
  --config /usr/local/services/cubetoolbox/Cubelet/config/config.toml \
  --dynamic-conf-path /usr/local/services/cubetoolbox/Cubelet/dynamicconf/conf.yaml \
  2>&1 | head -50
