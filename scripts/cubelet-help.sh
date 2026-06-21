#!/bin/bash
/usr/local/services/cubetoolbox/Cubelet/bin/cubelet --help 2>&1
echo "==="
/usr/local/services/cubetoolbox/Cubelet/bin/cubelet plugins 2>&1 | head -20
