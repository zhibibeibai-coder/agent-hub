#!/bin/bash
/usr/local/services/cubetoolbox/network-agent/bin/network-agent \
  --cubelet-config /usr/local/services/cubetoolbox/Cubelet/config/config.toml \
  --state-dir /usr/local/services/cubetoolbox/network-agent/state 2>&1
