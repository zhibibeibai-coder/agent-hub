# Agent Hub Demo Day Checklist

## 灞曠ず瀹氫綅

杩欐灞曠ず鍙瘉鏄庝竴浠朵簨锛欰gent Hub 宸茬粡浠庘€滆亰澶?Agent鈥濊蛋鍒扳€滄湰鍦板彲杩愯鐨勮渹缇ゅ伐浣滃彴 prototype鈥濄€傚畠鏈夋帴寰呭憳銆佸伐浣滆鍗曘€丏AG 缂栨帓銆丼ession 鎺у埗銆侀殧绂?worktree銆乼oken policy 灞€閮ㄥ涔犲拰鍙楠?smoke銆?
涓嶈鎶婂畠璇存垚瀹屾暣浜戠 managed agents 骞冲彴锛屼篃涓嶈鎶?fake harness銆乻kipped smoke銆乊AML 妯℃澘鎴栫嚎绋嬪彛澶寸粨璁哄寘瑁呮垚鐪熷疄浜у搧鑳藉姏銆?
## 寮€鍦?30 绉?
鎺ㄨ崘璇濇湳锛?
```text
Agent Hub 鎯冲仛鐨勬槸涓€涓?Agent 铚傜兢宸ヤ綔鍙般€傜敤鎴峰彧闈㈠涓€涓帴寰呭憳锛岃鍑虹洰鏍囧苟鎵瑰噯璁″垝锛涘悗闈㈢敱 Coordinator 鎷嗕换鍔°€佹帓 DAG銆佽皟搴︿笉鍚岃鑹茬殑 Agent锛屽啀鎶婃瘡涓妭鐐逛氦缁欐棤鐘舵€?Worker 鎵ц銆侫gent 璐熻矗鈥滄垜鏄皝鈥濓紝Session 璐熻矗鈥滄垜鍦ㄥ仛浠€涔堚€濓紝SessionStore 璐熻矗淇濆瓨鏈€鑱槑銆佹渶鍊煎緱澶嶇敤鐨勭姸鎬併€?```

## 鏂囨。鍏ュ彛

灞曠ず鏃舵寜杩欎釜椤哄簭鎵撳紑锛?
1. `docs/AGENT-HUB-SHOWCASE-PACK.md`锛氬睍绀哄寘鐩綍锛岃礋璐ｈ鏄庢暣濂楁潗鏂欐€庝箞鐢ㄣ€?2. `docs/AGENT-HUB-ONE-PAGER.md`锛氫竴椤电焊绠€浠嬶紝璐熻矗蹇€熻鏄庤繖鏄粈涔堛€佷负浠€涔堥渶瑕佸畠銆佺幇鍦ㄨ兘灞曠ず浠€涔堛€?3. `docs/AGENT-HUB-PRODUCT-INTRO.md`锛氫骇鍝佷粙缁嶄功锛岃礋璐ｈ鎰挎櫙銆佹灦鏋勫拰褰撳墠钀藉湴鑳藉姏銆?4. `docs/AGENT-HUB-ARCHITECTURE-DIAGRAMS.md`锛氭灦鏋勫浘鍐岋紝璐熻矗鎶婂洓灞傝В鑰︺€佷笁灞傝皟搴﹀拰涓ゆ潯 DAG 鐢诲嚭鏉ャ€?5. `docs/AGENT-HUB-DEMO-SCRIPT.md`锛氱幇鍦洪€愬瓧绋匡紝璐熻矗鍛婅瘔浣犳瘡涓€姝ヨ浠€涔堛€佽窇浠€涔堛€佹€庝箞鏀惰竟鐣屻€?6. `docs/AGENT-HUB-EVIDENCE-MATRIX.md`锛氳瘉鎹煩闃碉紝璐熻矗鍥炵瓟姣忎釜灞曠ず涓诲紶鐢卞摢浜涙祴璇曞拰鍛戒护鏀拺銆?7. `docs/AGENT-HUB-DEMO-OUTPUT-CHECKLIST.md`锛氳緭鍑哄鐓ц〃锛岃礋璐ｅ憡璇変綘姣忔潯鍛戒护鐪嬪摢浜涘叧閿銆?8. `docs/AGENT-HUB-SHOWCASE.md`锛氭紨绀?runbook锛岃礋璐ｅ憡璇変綘鐜板満璺戜粈涔堝懡浠ゃ€?9. `docs/AGENT-HUB-PRESENTATION.md`锛氳绋垮拰 Q&A锛岃礋璐ｆ帶鑺傚銆?10. `docs/AGENT-HUB-ROADMAP.md`锛氳矾绾垮浘锛岃礋璐ｅ洖绛斺€滀笅涓€姝ユ€庝箞鍋氣€濄€?11. `docs/REVIEW-BASELINE.md`锛氳瘉鎹竟鐣岋紝璐熻矗闃叉杩囧害澹版槑銆?
## 鐜板満鍛戒护椤哄簭

鍏堣窇鍏ㄩ噺鍋ュ悍妫€鏌ワ細

```powershell
$env:GOCACHE='E:\claude skill\agent-hub\.gocache'
$env:GOMODCACHE='E:\claude skill\agent-hub\.gomodcache'
E:\go\bin\go.exe test -count=1 ./...
```

鍐嶈窇鍑犳潯 focused showcase锛?
```powershell
E:\go\bin\go.exe test -count=1 ./cmd/hub -run "TestReceptionistApproveSoftwareWorkOrderRuns" -v
E:\go\bin\go.exe test -count=1 ./cmd/hub -run "DeepResearch" -v
E:\go\bin\go.exe test -count=1 ./cmd/hub ./internal/session -run "Session|Smartest|Fork|Rollback|Clone" -v
E:\go\bin\go.exe test -count=1 ./internal/orchestrator ./internal/tokenpolicy ./internal/session -run "TokenPolicy|TokenFeedback|Policy" -v
E:\go\bin\go.exe test -count=1 ./internal/gitops ./internal/worker -run "Worktree|AutoMerge|Verification" -v
E:\go\bin\go.exe test -count=1 ./internal/tools -run "Symlink|Junction|Workspace|ReadFile|WriteFile" -v
```

鏈€鍚庤窇 secret scan锛?
```powershell
rg -n "sk-ant-[A-Za-z0-9_-]{20,}|sk-[A-Za-z0-9_-]{20,}|tp-[A-Za-z0-9_-]{20,}|AKIA[0-9A-Z]{16}|-----BEGIN (RSA |OPENSSH |EC |DSA )?PRIVATE KEY-----" -S . -g "!**/.gomodcache/**" -g "!**/.gocache/**"
```

`rg` 娌℃湁杈撳嚭骞惰繑鍥?exit 1锛岃〃绀烘病鏈夊懡涓繖浜涙槑鏂?key 妯″紡銆?
## 鍙互寮鸿皟

- Receptionist task hall 宸叉湁浠诲姟鍒楄〃銆佸鎵广€佸彇娑堛€侀噸璺戙€佹浛鎹㈣妭鐐广€佹憳瑕佸拰 session 鎿嶄綔銆?- Coordinator / DAG 灞傚彲浠ユ妸浠诲姟鎷嗘垚 ready batch锛屽苟璁板綍 node run銆乧heckpoint銆乤rtifact 鍜?error evidence銆?- 杞欢鐮斿彂 flow 鏈?worktree/branch isolation锛岄獙璇侀€氳繃鎵?clean merge锛岄獙璇佸け璐ユ垨鍐茬獊涓嶆薄鏌撴簮 repo銆?- Deep Research flow 鏈変笁璺?fake-harness research branch銆乧heckpoint lineage銆乺eport 鍜?material bundle evidence銆?- Token policy 绗竴鐗囧凡缁忔秷璐瑰巻鍙?checkpoint metrics 鍜岀敤鎴峰弽棣堬紝鑳藉奖鍝?model override锛屽苟鑳界敤 `semantic_review` 鎶戝埗鐩茬洰 retry銆?- `read_file` / `write_file` 宸茬粡浠庡崟绾?`filepath.Rel` 鎻愬崌鍒?symlink/reparse-aware workspace confinement锛涘綋鍓?Windows 鐜閲岀洰褰?escape 璇诲啓娴嬭瘯閫氳繃锛屾枃浠?symlink 娴嬭瘯鍙兘鍥犳潈闄?skip銆?- 鍗曟矙鐩?CubeSandbox stdio MCP smoke 鏈夋湰鍦?VM/API 閫氳繃璁板綍銆?
## 涓嶈兘杩囧害澹版槑

- 涓嶈兘璇村畬鏁翠簯绔?managed agents 骞冲彴宸茬粡瀹屾垚銆?- 涓嶈兘璇村嚑鍗佷釜鐪熷疄瀹瑰櫒宸茬粡鑳芥樇澶滀笉鍋滃伐浣溿€?- 鍗充娇鏈潵鎷垮埌 two-worker live CubeSandbox 鎴栫湡瀹?cancellation/release 鐨?opt-in PASS transcript锛屼篃涓嶈兘鎶婂畠鎵╁ぇ鎴愮敓浜х骇瀹瑰櫒闆嗙兢璇佹槑銆?- 涓嶈兘璇?Docker/CubeSandbox provisioning controller 宸插畬鎴愩€?- 涓嶈兘璇村畬鏁?graph-wide token-efficiency engine 宸插畬鎴愩€?- 涓嶈兘璇村綋鍓嶈蒋浠剁爺鍙戞垨 Deep Research smoke 宸茶瘉鏄庣湡瀹炵敓浜ц川閲忋€?
## CubeSandbox 鍙ｅ緞

榛樿灞曠ず涓嶈璺?live CubeSandbox parallel smoke銆傚彲浠ヨ锛?
```text
鍗曟矙鐩?CubeSandbox stdio MCP smoke 鏈夋湰鍦?VM/API 閫氳繃璁板綍锛泃wo-worker live CubeSandbox DAG sibling smoke銆佺湡瀹?CubeSandbox cancellation/release smoke銆佷互鍙?CubeSandbox launch provisioning smoke 鐩墠鍙繚鐣?opt-in gate銆傛病鏈夊畬鏁?PASS transcript 鏃讹紝鍙鈥滄祴璇曢棬宸插瓨鍦紝褰撳墠涓嶅绉板凡璇佹槑鈥濄€?```

鍙湁鍛戒护杈撳嚭鍚屾椂鍖呭惈杩欎簺鍐呭锛屾墠鑳借 two-worker live concurrency 宸茶瘉鏄庯細

- `AGENT_HUB_RUN_CUBESANDBOX_PARALLEL_SMOKE=1`
- 鐪熷疄 `CUBE_API_URL`
- 鐪熷疄 `CUBE_TEMPLATE_ID`
- `go test ./internal/worker -run TestCubeSandboxDAGSiblingsRunOnTwoLiveSandboxWorkersConcurrently -count=1 -v`
- `--- PASS: TestCubeSandboxDAGSiblingsRunOnTwoLiveSandboxWorkersConcurrently`
- package 绾?`PASS` / `ok github.com/zhibibeibai-coder/agent-hub/internal/worker`

鍙湁鍛戒护杈撳嚭鍚屾椂鍖呭惈杩欎簺鍐呭锛屾墠鑳借 live cancellation/release 宸茶瘉鏄庯細

- `AGENT_HUB_RUN_CUBESANDBOX_CANCEL_SMOKE=1`
- 鐪熷疄 `CUBE_API_URL`
- 鐪熷疄 `CUBE_TEMPLATE_ID`
- `go test ./internal/worker -run TestWorkOrderRunnerCancelReleasesLiveCubeSandboxWorker -count=1 -v`
- `--- PASS: TestWorkOrderRunnerCancelReleasesLiveCubeSandboxWorker`
- factory stats 鍖呭惈 `created:1 destroyed:1 active:0`

## 鍏滃簳绛栫暐

濡傛灉鐜板満鏌愭潯闀挎祴璇曞け璐ワ紝涓嶈纭拺锛?
- 杞欢鐮斿彂锛氭敼璺?`TestReceptionistApproveSoftwareWorkOrderRuns` focused 鍛戒护锛屽苟灞曠ず `AGENT-HUB-SHOWCASE.md` 瀵瑰簲娈佃惤銆?- Deep Research锛氬睍绀?focused `DeepResearch` 杈撳嚭鍜?`cmd/hub/receptionist_deep_research_test.go`銆?- CubeSandbox锛氬睍绀哄崟娌欑洅 stdio MCP 鐨勬湰鍦?VM/API 閫氳繃璁板綍锛屼互鍙?three live smoke 鐨?opt-in gate锛涘鏋滅幇鍦轰笉澶嶈窇锛屼笉璇?live 骞跺彂銆乴ive 鍙栨秷閲婃斁鎴?live provisioning 宸插畬鎴愩€?- 宸ュ叿瀹夊叏锛氳鏄庢枃浠?symlink 娴嬭瘯鍙兘鍦?Windows 闈炵鐞嗗憳鐜 skip锛屼絾鐩綍 symlink/junction escape 璇诲啓娴嬭瘯鏄綋鍓嶅疄璇併€?
## 鏀跺熬鍙?
```text
Agent Hub 杩樹笉鏄畬鏁翠簯绔?managed agents 骞冲彴锛屼絾瀹冨凡缁忔妸铚傜兢绯荤粺鐨勫叧閿竟鐣岀珛璧锋潵浜嗭細鎺ュ緟鍛樻帴鍗曪紝Coordinator 鎸囨尌锛孉gent 瀹氫箟韬唤锛孲ession 淇濆瓨浠诲姟锛學orker 浣滀负鏃犵姸鎬佸弻鎵嬫墽琛岋紝浜х墿鍜岃瘉鎹洖鍒?task hall銆?```
