#!/bin/bash
# CubeSandbox VMware VM 涓€閿畨瑁呰剼鏈?# 鐢ㄦ硶: sudo bash install-cubesandbox-vm.sh

set -euo pipefail

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

log()  { echo -e "${CYAN}[CubeSandbox]${NC} $1"; }
ok()   { echo -e "${GREEN}[OK]${NC} $1"; }
warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
err()  { echo -e "${RED}[ERR]${NC} $1"; }

# 鈹€鈹€鈹€ Step 0: Pre-flight 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€
log "Checking prerequisites..."

KVM_AVAILABLE=false
if [ -e /dev/kvm ]; then
    KVM_AVAILABLE=true
    ok "/dev/kvm present 鈥?hardware acceleration enabled"
else
    warn "/dev/kvm not found 鈥?CubeSandbox will use QEMU software emulation (slower but works)"
    warn "To enable KVM: shut down VM 鈫?Settings 鈫?CPU 鈫?check 'Virtualize Intel VT-x/EPT or AMD-V/RVI'"
fi

if [ "$EUID" -ne 0 ]; then
    err "Must run as root. Use: sudo bash install-cubesandbox-vm.sh"
    exit 1
fi
ok "Running as root"

# 鈹€鈹€鈹€ Step 1: Install dependencies 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€
log "Installing system dependencies..."

apt-get update -qq
apt-get install -y -qq \
    curl wget git \
    build-essential \
    qemu-kvm libvirt-daemon-system libvirt-clients bridge-utils \
    jq net-tools \
    ca-certificates gnupg lsb-release \
    > /dev/null 2>&1

ok "Dependencies installed"

# 鈹€鈹€鈹€ Step 2: Install Docker 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€
log "Checking Docker..."
if ! command -v docker &> /dev/null; then
    log "Installing Docker..."
    curl -fsSL https://get.docker.com | bash > /dev/null 2>&1
    systemctl start docker
    systemctl enable docker
    usermod -aG docker ubuntu 2>/dev/null || true
    ok "Docker installed"
else
    ok "Docker already installed ($(docker --version))"
fi

# 鈹€鈹€鈹€ Step 3: Install CubeSandbox 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€
log "Installing CubeSandbox..."

CUBE_VERSION="${CUBE_VERSION:-v0.1.2}"
INSTALL_DIR="${INSTALL_DIR:-/opt/cubesandbox}"

if [ -f "${INSTALL_DIR}/bin/cubeapi" ]; then
    warn "CubeSandbox already installed at ${INSTALL_DIR}"
    read -p "Reinstall? [y/N] " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        log "Skipping installation."
    else
        rm -rf "${INSTALL_DIR}"
    fi
fi

if [ ! -d "${INSTALL_DIR}" ]; then
    mkdir -p "${INSTALL_DIR}"
    cd /tmp

    log "Downloading CubeSandbox installer..."
    curl -sL https://github.com/tencentcloud/CubeSandbox/raw/master/deploy/one-click/online-install.sh \
        -o /tmp/cubesandbox-install.sh

    export CUBE_INSTALL_DIR="${INSTALL_DIR}"
    bash /tmp/cubesandbox-install.sh

    ok "CubeSandbox installed to ${INSTALL_DIR}"
fi

# 鈹€鈹€鈹€ Step 4: Start services 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€
log "Starting CubeSandbox services..."

if curl -s http://localhost:3000/health > /dev/null 2>&1; then
    ok "CubeAPI already running on :3000"
else
    cd "${INSTALL_DIR}"

    if [ -f "bin/cubemaster" ]; then
        nohup bin/cubemaster --config etc/cubemaster.yaml > /var/log/cubemaster.log 2>&1 &
        sleep 2
        ok "CubeMaster started"
    fi

    if [ -f "bin/cubelet" ]; then
        nohup bin/cubelet --config etc/cubelet.yaml > /var/log/cubelet.log 2>&1 &
        sleep 2
        ok "Cubelet started"
    fi

    if [ -f "bin/cubeproxy" ]; then
        nohup bin/cubeproxy --config etc/cubeproxy.yaml > /var/log/cubeproxy.log 2>&1 &
        sleep 1
        ok "CubeProxy started"
    fi

    if [ -f "bin/cubeapi" ]; then
        nohup bin/cubeapi --config etc/cubeapi.yaml > /var/log/cubeapi.log 2>&1 &
        sleep 2
        ok "CubeAPI started on :3000"
    fi
fi

# 鈹€鈹€鈹€ Step 5: Verify health 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€
log "Verifying health..."

for i in $(seq 1 15); do
    if curl -s http://localhost:3000/health > /dev/null 2>&1; then
        ok "CubeAPI health check passed"
        break
    fi
    if [ $i -eq 15 ]; then
        err "CubeAPI failed to start. Check logs:"
        err "  cat /var/log/cubeapi.log"
        err "  cat /var/log/cubemaster.log"
        err "  cat /var/log/cubelet.log"
        exit 1
    fi
    sleep 2
done

# 鈹€鈹€鈹€ Step 6: Pull agent template image 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€
log "Pulling agent sandbox image..."
docker pull ccr.ccs.tencentyun.com/ags-image/sandbox-code:latest 2>&1 | tail -1
ok "Image pulled"

# 鈹€鈹€鈹€ Step 7: Create template 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€
log "Creating sandbox template..."

TEMPLATE_ID=$(cubemastercli tpl create-from-image \
    --image ccr.ccs.tencentyun.com/ags-image/sandbox-code:latest \
    --writable-layer-size 1G \
    --cpu 2000 --memory 4000 \
    --expose-port 49999 \
    --expose-port 49983 \
    --probe 49999 2>&1 | grep -oP 'tpl-\w+' || echo "")

if [ -z "$TEMPLATE_ID" ]; then
    TEMPLATE_ID=$(cubemastercli tpl list 2>&1 | grep -oP 'tpl-\w+' | head -1 || echo "")
fi

if [ -n "$TEMPLATE_ID" ]; then
    ok "Template created: ${TEMPLATE_ID}"
else
    warn "Could not auto-create template. Create manually:"
    warn "  cubemastercli tpl create-from-image --image ccr.ccs.tencentyun.com/ags-image/sandbox-code:latest --writable-layer-size 1G --expose-port 49999 --expose-port 49983 --probe 49999"
fi

# 鈹€鈹€鈹€ Step 8: Summary 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€
VM_IP=$(hostname -I | awk '{print $1}')
echo ""
echo "鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲"
echo -e "${GREEN}  CubeSandbox installation complete!${NC}"
echo "鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲"
echo ""
echo "  API endpoint:  http://${VM_IP}:3000"
echo "  Template ID:   ${TEMPLATE_ID:-<create manually>}"
echo "  Health check:  curl http://${VM_IP}:3000/health"
echo ""
echo "  On your Windows host, set these env vars:"
echo "    export CUBE_API_URL=http://${VM_IP}:3000"
echo "    export CUBE_API_KEY=dummy"
echo "    export CUBE_TEMPLATE_ID=${TEMPLATE_ID:-tpl-xxxxxxxx}"
echo ""
echo "  Manage templates:"
echo "    cubemastercli tpl list"
echo "鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲鈺愨晲"
