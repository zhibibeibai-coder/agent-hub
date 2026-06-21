# Agent Hub Evidence Matrix

杩欎唤鐭╅樀缁欏睍绀哄拰绛旂枒浣跨敤銆傚畠鎶婃瘡涓彲灞曠ず涓诲紶缁戝畾鍒板綋鍓嶅彲杩愯璇佹嵁锛屽苟鍐欐竻妤氫笉鑳借秺鐣岀殑鍦版柟銆?
## 浣跨敤鏂瑰紡

- 灞曠ず鏃跺厛璁蹭骇鍝侊紝鍐嶇敤杩欏紶琛ㄥ洖绛斺€滃嚟浠€涔堣繖涔堣鈥濄€?- 琛ㄩ噷鐨勫懡浠ゆ槸鏈湴鍙楠屽叆鍙ｏ紝涓嶇瓑浜庣敓浜ц川閲忚瘉鏄庛€?- `REVIEW-BASELINE.md` 浠嶆槸鏈€缁堣瘉鎹竟鐣岋紱杩欎唤鐭╅樀鍙槸灞曠ず绱㈠紩銆?
## 灞曠ず涓诲紶涓庤瘉鎹?
| 灞曠ず涓诲紶 | 鍙紩鐢ㄨ瘉鎹?| 寤鸿鍛戒护 | 杈圭晫 |
| --- | --- | --- | --- |
| Receptionist 鏄敤鎴峰叆鍙ｏ紝task hall 鑳芥帴鍗曞拰绠＄悊浠诲姟 | `cmd/hub` receptionist tests锛泃ask summary銆乤pprove銆乧ancel銆乺erun銆乺eplace銆乻ession controls | `E:\go\bin\go.exe test -count=1 ./cmd/hub -run "Receptionist|WorkOrder|Cancel|PolicyReplacement" -v` | 杩欐槸鏈湴 CLI/task hall 璇佹嵁锛屼笉鏄簯绔骇鍝佸叆鍙?|
| Coordinator / DAG 灞傝兘鎷嗘垚 ready batch 骞惰褰曡瘉鎹?| `internal/orchestrator`銆乣cmd/hub` software/deep-research smokes | `E:\go\bin\go.exe test -count=1 ./internal/orchestrator ./cmd/hub -run "DAG|Software|DeepResearch" -v` | 璇佹槑璋冨害缁撴瀯锛屼笉璇佹槑鐪熷疄涓氬姟璐ㄩ噺 |
| 杞欢鐮斿彂 flow 鏈夐殧绂?worktree 鍜岄獙璇侀棬绂?| `internal/gitops/worktree_test.go`銆乣internal/worker/worktree_isolation_test.go`銆乻oftware approval smokes | `E:\go\bin\go.exe test -count=1 ./internal/gitops ./internal/worker -run "Worktree|AutoMerge|Verification" -v` | 璇佹槑闅旂銆乧lean merge銆佸け璐ヤ笉姹℃煋婧?repo锛涗笉璇佹槑鐪熷疄 coding/review/test 璐ㄩ噺 |
| task hall approval 鑳借窇杞欢 DAG 鍨傜洿鍒囩墖 | `cmd/hub/receptionist_software_*_test.go` | `E:\go\bin\go.exe test -count=1 ./cmd/hub -run "TestReceptionistApproveSoftwareWorkOrderRuns" -v` | 16-node flow 鏄?fake-harness 鏋舵瀯璇佹嵁 |
| Deep Research 鏈夊苟鍙戝垎鏀€乧heckpoint lineage 鍜?artifact evidence | `cmd/hub/receptionist_deep_research_test.go` | `E:\go\bin\go.exe test -count=1 ./cmd/hub -run "DeepResearch" -v` | fake-harness smoke锛屼笉璇佹槑鐪熷疄 web/source retrieval 璐ㄩ噺 |
| SessionStore 鏀寔 fork銆乺ollback銆乧lone-smartest | `internal/session` tests 鍜?task hall session tests | `E:\go\bin\go.exe test -count=1 ./cmd/hub ./internal/session -run "Session|Smartest|Fork|Rollback|Clone" -v` | 褰撳墠鏄樉寮?node/task session 鎿嶄綔锛屼笉鏄畬鏁磋嚜鍔?session tree orchestration |
| Token policy 宸叉湁灞€閮ㄥ涔犻棴鐜?| `internal/tokenpolicy`銆乣internal/orchestrator/token_policy_test.go`銆乻ession feedback tests | `E:\go\bin\go.exe test -count=1 ./internal/orchestrator ./internal/tokenpolicy ./internal/session -run "TokenPolicy|TokenFeedback|Policy" -v` | 鍙鐩?model override銆乽ser feedback銆乻emantic_review銆侀儴鍒?checkpoint reuse锛涗笉鏄畬鏁?graph-wide token engine |
| read_file/write_file 鏈?workspace confinement | `internal/tools/path_guard_test.go` | `E:\go\bin\go.exe test -count=1 ./internal/tools -run "Symlink|Junction|Workspace|ReadFile|WriteFile" -v` | Windows 鏂囦欢 symlink 娴嬭瘯鍙兘 skip锛涚洰褰?symlink/junction escape 璇诲啓鏄綋鍓嶅疄璇?|
| fake sandbox runtime 璇佹槑 sandbox-backed sibling parallel | `internal/worker/sandbox_parallel_test.go`銆乣sandbox_dag_parallel_test.go` | `E:\go\bin\go.exe test -count=1 ./internal/worker -run "Sandbox.*Parallel|DAGSiblings" -v` | fake runtime 璇佹嵁锛屼笉绛変簬鐪熷疄 CubeSandbox 鍙?worker |
| runner-to-sandbox cancellation release 鏈変唬鐮佺骇璇佹嵁 | `internal/worker/sandbox_runner_cancel_test.go`銆乣sandbox_cancel_test.go` | `E:\go\bin\go.exe test -count=1 ./internal/worker -run "Cancel.*Sandbox|SandboxWorkerCancel" -v` | fake runtime release 璇佹嵁锛屼笉绛変簬鐪熷疄 CubeSandbox cancellation/release |
| 鍗曟矙鐩?CubeSandbox stdio MCP smoke 鏈?opt-in 璇佹嵁璺緞 | `internal/worker/sandbox_mcp_process_smoke_test.go`銆乣docs/CUBESANDBOX-MCP-SMOKE.md` | opt-in: `AGENT_HUB_RUN_CUBESANDBOX_SMOKE=1 ... go test -count=1 ./internal/worker -run TestCubeSandboxStdioMCPProcessSmoke -v` | 榛樿娴嬭瘯 skip锛涙病鏈夋湰娆?transcript 灏变笉瑕佽鈥滄垜鍒氬鐜伴€氳繃鈥?|
| two-worker live CubeSandbox 骞跺彂宸叉湁褰撳墠 PASS transcript | `internal/worker/sandbox_dag_parallel_smoke_test.go`銆乣docs/CUBESANDBOX-LIVE-PROOF-20260610.md` | `AGENT_HUB_RUN_CUBESANDBOX_PARALLEL_SMOKE=1 ... go test -count=1 ./internal/worker -run TestCubeSandboxDAGSiblingsRunOnTwoLiveSandboxWorkersConcurrently -v` | 2026-06-10 鏈湴 VM/API 璇佹槑 two live sandbox sibling nodes 骞跺彂銆乧reate/destroy銆乧heckpoint/run record锛涗粛涓嶆槸鐢熶骇 worker fleet |
| live CubeSandbox cancellation/release 宸叉湁褰撳墠 PASS transcript | `internal/worker/sandbox_cancel_live_smoke_test.go`銆乣docs/CUBESANDBOX-LIVE-PROOF-20260610.md` | `AGENT_HUB_RUN_CUBESANDBOX_CANCEL_SMOKE=1 ... go test -count=1 ./internal/worker -run TestWorkOrderRunnerCancelReleasesLiveCubeSandboxWorker -v` | 2026-06-10 鏈湴 VM/API 璇佹槑 `WorkOrderRunner -> Hub -> DAG -> Pool -> SandboxWorker` 鍙栨秷鍚?release/destroy锛涗粛涓嶆槸鐢熶骇 worker fleet |
| CubeSandbox launch provisioning 宸叉湁褰撳墠 PASS transcript | `internal/worker/launch_sandbox_provision_live_smoke_test.go`銆乣docs/CUBESANDBOX-LIVE-PROOF-20260610.md` | `AGENT_HUB_RUN_CUBESANDBOX_PROVISION_SMOKE=1 ... go test -count=1 ./internal/worker -run TestLiveCubeSandboxLaunchRequestProvisionsBeforeRegistryHeartbeat -v` | 2026-06-10 鏈湴 VM/API 璇佹槑鐪熷疄 create/destroy-gated registry admission锛涗粛涓嶆槸瀹屾暣杩滅▼ worker/container fleet |
| launch request 鐢熷懡鍛ㄦ湡鐘舵€佸彲瀹¤ | `internal/worker/launch_lifecycle_status_test.go`銆乣internal/worker/launch_status.go` | `E:\go\bin\go.exe test -count=1 ./internal/worker -run "LaunchStatus|LaunchLifecycle|LaunchController" -v` | 璇佹槑鎺у埗闈㈣兘璁板綍 launching/launched/admitted/retired/failed锛屽苟鑳介€氳繃 registry TTL 瑙﹀彂閫€褰瑰拰 destroy hook锛涗笉鏄繙绋嬪父椹?worker/container |
| worker process contract admission fail-closed | `internal/worker/worker_process_contract.go`銆乣internal/worker/registration_contract.go`銆乣internal/worker/registration_controller_test.go` | `E:\go\bin\go.exe test -count=1 ./internal/worker -run "WorkerRegistrationController|WorkerProcessContract" -v` | 澹版槑 v1 contract 鐨?registry worker 蹇呴』 `health=healthy` 涓?`readiness=ready` 鎵嶈兘 admission锛涜繖鏄噯鍏ュ崗璁紝涓嶆槸瀹屾暣 worker process/fleet |
| worker process task/result envelope fail-closed | `internal/worker/worker_process_envelope.go`銆乣internal/worker/worker_process_envelope_test.go` | `E:\go\bin\go.exe test -count=1 ./internal/worker -run "WorkerProcessContractWorker" -v` | `Pool.Dispatch` 鍙粡杩?contract adapter 鏍￠獙 task/node/session/checkpoint/workspace refs锛屼互鍙?result artifact/log refs锛涜繖浠嶄笉鏄湡瀹炶繙绋?worker transport |
| worker process file transport 鏈€灏忛棴鐜?| `internal/worker/worker_process_transport.go`銆乣internal/worker/worker_process_transport_test.go` | `E:\go\bin\go.exe test -count=1 ./internal/worker -run "FileWorkerProcessQueue|RunOneWorkerProcessTask" -v` | 璇佹槑鏈湴 file-backed pending -> claimed -> succeeded/failed result envelope 鐘舵€佹満锛涗笉鏄敓浜у垎甯冨紡闃熷垪銆佷笉鏄?Docker/CubeSandbox 闀块┗ worker |
| Docker/CubeSandbox provisioning controller 鏈畬鎴?| `REVIEW-BASELINE.md` 鏈畬鎴愰」 | 涓嶈窇婕旂ず鍛戒护 | 褰撳墠鏄?create/destroy-gated registry admission 鍔犳帶鍒堕潰鐢熷懡鍛ㄦ湡鐘舵€侊紝涓嶆槸闀挎湡 worker 杩涚▼/container 鐨勫垱寤恒€佸仴搴锋鏌ュ拰鍒嗗竷寮忓彂鐜?|

## 灞曠ず鍓嶆帹鑽愬懡浠?
```powershell
$env:GOCACHE='E:\claude skill\agent-hub\.gocache'
$env:GOMODCACHE='E:\claude skill\agent-hub\.gomodcache'
E:\go\bin\go.exe test -count=1 ./...
```

```powershell
rg -n "sk-ant-[A-Za-z0-9_-]{20,}|sk-[A-Za-z0-9_-]{20,}|tp-[A-Za-z0-9_-]{20,}|AKIA[0-9A-Z]{16}|-----BEGIN (RSA |OPENSSH |EC |DSA )?PRIVATE KEY-----" -S . -g "!**/.gomodcache/**" -g "!**/.gocache/**"
```

## Live CubeSandbox 瀹ｇО闂ㄦ

鍙湁杈撳嚭鍚屾椂鍖呭惈杩欎簺鍐呭锛屾墠鑳芥妸瀵瑰簲 live smoke 鍐欐垚鈥滃凡璇佹槑鈥濓細

- opt-in 鐜鍙橀噺涓?`1`
- 鐪熷疄 `CUBE_API_URL`
- 鐪熷疄 `CUBE_TEMPLATE_ID`
- 鐩爣 `go test` 鍛戒护
- 娴嬭瘯绾?`--- PASS`
- package 绾?`PASS` / `ok github.com/zhibibeibai-coder/agent-hub/internal/worker`

娌℃湁鏈 transcript锛屽氨鍙锛歳epo 鏈夊搴?opt-in gate锛屼絾褰撳墠灞曠ず鍖呬笉瀹ｇО live smoke 宸茶瘉鏄庛€?