# CubeSandbox MCP Smoke Test

This smoke verifies the real `SandboxHandle` stdio MCP bridge:

1. create a CubeSandbox from `CUBE_TEMPLATE_ID`
2. start a tiny Python stdio MCP server inside `/workspace`
3. bridge local MCP client IO through sandbox-side FIFOs
4. run `initialize`, `tools/list`, and `tools/call`
5. stop the sandbox MCP process and release the sandbox

The test is opt-in so normal `go test ./...` does not create VMs.

## Run

```powershell
$env:AGENT_HUB_RUN_CUBESANDBOX_SMOKE = "1"
$env:CUBE_API_URL = "http://<cube-api-host>:3000"
$env:CUBE_API_KEY = "dummy"
$env:CUBE_TEMPLATE_ID = "<template-id>"
$env:GOCACHE = "E:\claude skill\agent-hub\.gocache"
$env:GOMODCACHE = "E:\claude skill\agent-hub\.gomodcache"
& 'E:\go\bin\go.exe' test ./internal/worker -run TestCubeSandboxStdioMCPProcessSmoke -count=1 -v
```

## Expected Result

- The test should pass.
- The returned MCP tool result should be `echo: hello from CubeSandbox`.
- If CubeSandbox is unavailable, the test should fail with health-check or acquire details.

## Additional Live Smokes

The two-worker DAG sibling smoke is an opt-in gate for proving two live CubeSandbox workers can run sibling DAG nodes concurrently and release/destroy both handles. Do not claim it as proven without a complete PASS transcript from the current evidence set:

```powershell
$env:AGENT_HUB_RUN_CUBESANDBOX_PARALLEL_SMOKE = "1"
$env:CUBE_API_URL = "http://<cube-api-host>:3000"
$env:CUBE_API_KEY = "dummy"
$env:CUBE_TEMPLATE_ID = "<template-id>"
$env:GOCACHE = "E:\claude skill\agent-hub\.gocache"
$env:GOMODCACHE = "E:\claude skill\agent-hub\.gomodcache"
& 'E:\go\bin\go.exe' test ./internal/worker -run TestCubeSandboxDAGSiblingsRunOnTwoLiveSandboxWorkersConcurrently -count=1 -v
```

The cancellation/release smoke is an opt-in gate for proving `WorkOrderRunner -> Hub -> DAG -> Pool -> SandboxWorker` cancellation reaches a live CubeSandbox worker and still releases/destroys the acquired handle. Do not claim it as proven without a complete PASS transcript:

```powershell
$env:AGENT_HUB_RUN_CUBESANDBOX_CANCEL_SMOKE = "1"
$env:CUBE_API_URL = "http://<cube-api-host>:3000"
$env:CUBE_API_KEY = "dummy"
$env:CUBE_TEMPLATE_ID = "<template-id>"
$env:GOCACHE = "E:\claude skill\agent-hub\.gocache"
$env:GOMODCACHE = "E:\claude skill\agent-hub\.gomodcache"
& 'E:\go\bin\go.exe' test ./internal/worker -run TestWorkOrderRunnerCancelReleasesLiveCubeSandboxWorker -count=1 -v
```

The launch provisioning smoke is an opt-in gate for proving a sandbox launch request creates and destroys a live CubeSandbox before the registry heartbeat is written and admitted into the worker pool. Do not claim it as proven without a complete PASS transcript:

```powershell
$env:AGENT_HUB_RUN_CUBESANDBOX_PROVISION_SMOKE = "1"
$env:CUBE_API_URL = "http://<cube-api-host>:3000"
$env:CUBE_API_KEY = "dummy"
$env:CUBE_TEMPLATE_ID = "<template-id>"
$env:GOCACHE = "E:\claude skill\agent-hub\.gocache"
$env:GOMODCACHE = "E:\claude skill\agent-hub\.gomodcache"
& 'E:\go\bin\go.exe' test ./internal/worker -run TestLiveCubeSandboxLaunchRequestProvisionsBeforeRegistryHeartbeat -count=1 -v
```

## Notes

- The sandbox image must have `bash`, `mkfifo`, and `python3`.
- The bridge uses sandbox-side FIFOs under `/tmp/agent-hub-mcp-*`.
- When CubeAPI does not expose `/sandboxes/{id}/commands`, `SandboxHandle.Execute()` uses CubeSandbox envd through the path proxy `/sandbox/{id}/49983/process.Process/Start`.
- envd process calls use Connect envelope framing; stdout/stderr events are base64-decoded before returning to the worker.
- The MCP server launch is detached with `nohup setsid sh -c ...` so the long-running stdio process does not keep the envd launch command open.
- The smoke destroys the sandbox synchronously on all test exits to avoid leaving failed sandboxes behind.
- Ordinary unit tests use a scripted executor and do not require CubeSandbox.

## Stale Runtime Cleanup

If CubeAPI health reports `sandboxes:0` but sandbox creation fails with `no more resource`, check for stale cubelet runtime objects inside the VM:

```bash
cd /path/to/agent-hub
scripts/cleanup-cubesandbox-stale-runtime.sh
scripts/cleanup-cubesandbox-stale-runtime.sh --apply
```

The script is dry-run by default and refuses cleanup unless CubeAPI reports `sandboxes:0`.
