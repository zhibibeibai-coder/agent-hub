#!/bin/bash
echo "=== cubelet version ==="
/usr/local/services/cubetoolbox/Cubelet/bin/cubelet -v 2>&1
echo "=== binary info ==="
file /usr/local/services/cubetoolbox/Cubelet/bin/cubelet 2>&1
