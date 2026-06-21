#!/usr/bin/env bash
set -euo pipefail

APPLY=0
API_URL="${CUBE_API_URL:-http://localhost:3000}"
CUBELET_SOCK="${CUBELET_SOCK:-/data/cubelet/cubelet.sock}"
NAMESPACE="${CUBELET_NAMESPACE:-default}"

for arg in "$@"; do
  case "$arg" in
    --apply) APPLY=1 ;;
    --api-url=*) API_URL="${arg#*=}" ;;
    --socket=*) CUBELET_SOCK="${arg#*=}" ;;
    --namespace=*) NAMESPACE="${arg#*=}" ;;
    *)
      echo "unknown argument: $arg" >&2
      exit 2
      ;;
  esac
done

echo "CubeSandbox stale runtime cleanup"
echo "api_url=$API_URL"
echo "socket=$CUBELET_SOCK"
echo "namespace=$NAMESPACE"

health="$(curl -fsS "$API_URL/health")"
echo "health=$health"
case "$health" in
  *'"sandboxes":0'*)
    ;;
  *)
    echo "refusing cleanup: CubeAPI does not report sandboxes:0" >&2
    echo "rerun only after active sandboxes are released, or inspect manually" >&2
    exit 1
    ;;
esac

containers="$(sudo ctr -a "$CUBELET_SOCK" -n "$NAMESPACE" containers ls -q | tr -d '\r')"
tasks="$(sudo ctr -a "$CUBELET_SOCK" -n "$NAMESPACE" tasks ls -q | tr -d '\r')"

if [[ -z "$containers" && -z "$tasks" ]]; then
  echo "no stale cubelet tasks or containers found"
  exit 0
fi

echo "tasks:"
if [[ -n "$tasks" ]]; then
  echo "$tasks"
else
  echo "(none)"
fi
echo "containers:"
if [[ -n "$containers" ]]; then
  echo "$containers"
else
  echo "(none)"
fi

if [[ "$APPLY" != "1" ]]; then
  echo "dry run only; rerun with --apply to clean these stale runtime objects"
  exit 0
fi

while IFS= read -r id; do
  [[ -z "$id" ]] && continue
  echo "killing task $id"
  sudo ctr -a "$CUBELET_SOCK" -n "$NAMESPACE" tasks kill --signal SIGKILL "$id" 2>/dev/null || true
  sudo ctr -a "$CUBELET_SOCK" -n "$NAMESPACE" tasks rm "$id" 2>/dev/null || true
done <<< "$tasks"

while IFS= read -r id; do
  [[ -z "$id" ]] && continue
  echo "removing container $id"
  sudo ctr -a "$CUBELET_SOCK" -n "$NAMESPACE" containers rm "$id" 2>/dev/null || true
done <<< "$containers"

echo "remaining tasks:"
sudo ctr -a "$CUBELET_SOCK" -n "$NAMESPACE" tasks ls
echo "remaining containers:"
sudo ctr -a "$CUBELET_SOCK" -n "$NAMESPACE" containers ls
