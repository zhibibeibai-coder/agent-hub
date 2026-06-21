# Agent Hub 鎴愬搧灞曠ず Runbook

## 灞曠ず鐩爣

杩欐灞曠ず鐨勯噸鐐逛笉鏄瘉鏄庢墍鏈夋効鏅兘宸茬粡瀹屾垚锛岃€屾槸璁╄浼楃湅鍒?Agent Hub 宸茬粡鍏峰涓€涓渹缇ゅ伐浣滃彴鐨勯鏋讹細

- 涓€涓?Receptionist 鍓嶅彴鎺ヤ綇鐢ㄦ埛鎰忓浘銆?- 涓€涓?Coordinator / DAG 灞傛妸浠诲姟鎷嗘垚鍙苟琛岃妭鐐广€?- Worker 浣滀负鎵ц鎵嬶紝鎸夎鑹层€佸伐鍏枫€丼ession銆亀orktree 鎴?sandbox policy 鎵ц鑺傜偣銆?- task hall 鍙互瀹℃壒銆佸彇娑堛€侀噸璺戙€佹浛鎹㈣妭鐐广€佹煡鐪嬫憳瑕併€?- Session銆乧heckpoint銆乤rtifact銆亀orktree report銆乼oken policy evidence 浼氬洖娴佸埌浠诲姟鐘舵€侀噷銆?
灞曠ず鏃惰鍙嶅寮鸿皟锛氳繖鏄湰鍦板彲杩愯鐨?swarm prototype锛屼笉鏄凡缁忓畬鎴愮殑鐢熶骇绾т簯绔?managed agents 骞冲彴銆?
## 3 鍒嗛挓璁叉硶

寮€鍦哄彲浠ヨ繖鏍疯锛?
> Agent Hub 鎯宠В鍐崇殑鏄€淎I 鑳戒笉鑳介暱鏈熸浛鎴戝伐浣溾€濈殑闂銆傜敤鎴峰彧闈㈠涓€涓帴寰呭憳锛岃娓呮鐩爣骞舵壒鍑嗚鍒掞紱鍚庨潰鐢?Coordinator 鎷嗕换鍔°€佹帓 DAG銆佽皟搴︿笉鍚岃鑹茬殑 Agent锛屽啀鎶婃瘡涓妭鐐逛氦缁欐棤鐘舵€?Worker 鎵ц銆俉orker 鍙互杩愯鍦?goroutine銆侀殧绂?worktree 鎴?sandbox 璺緞閲岋紝鎵ц瀹屾妸妫€鏌ョ偣銆佷骇鐗╁拰璇佹嵁浜ゅ洖绯荤粺銆侫gent 璐熻矗鈥滄垜鏄皝鈥濓紝Session 璐熻矗鈥滄垜鍦ㄥ仛浠€涔堚€濓紝SessionStore 璐熻矗淇濆瓨鍝釜鐘舵€佹渶鑱槑銆佹渶鍊煎緱澶嶇敤銆?
鐒跺悗璁蹭笁灞傦細

- 瀹氫箟灞傦細DAG 鎻忚堪杞欢鐮斿彂銆丏eep Research 绛変笟鍔℃祦绋嬨€?- 涓绘帶灞傦細Receptionist銆丆oordinator銆丏AGEngine銆丳ool 璐熻矗鎺ュ崟銆佹媶瑙ｃ€佽皟搴﹀拰鎭㈠銆?- 鎵ц灞傦細Worker / Harness / Tools / Sandbox 璐熻矗鍏蜂綋鎵ц锛屾墽琛屽悗閲婃斁鐜銆?
鏈€鍚庢敹涓€鍙ワ細

> 浠婂ぉ灞曠ず鐨勬槸宸茬粡鑳借窇鐨勬湰鍦板伐浣滃彴鍒囩墖锛歵ask hall銆亀ork order銆佽蒋浠剁爺鍙?worktree flow銆丏eep Research fake-harness flow銆丼ession 鎺у埗銆乼oken policy 灞€閮ㄥ涔犲拰 launch request 鐢熷懡鍛ㄦ湡鐘舵€併€傜湡瀹炲弻 CubeSandbox 骞跺彂鍜?cancellation/release 鐩墠鍙綔涓?opt-in smoke gate 灞曠ず锛孌ocker/CubeSandbox provisioning controller 浠嶅湪楠屾敹闂ㄦ閲屻€?
## 10 鍒嗛挓婕旂ず璺嚎

### 1. 灞曠ず浜у搧浠嬬粛鍜岃矾绾垮浘

```powershell
Get-Content .\docs\AGENT-HUB-PRODUCT-INTRO.md
Get-Content .\docs\AGENT-HUB-ROADMAP.md
```

瑕佽鐨勭偣锛?
- managed agents 鍏ā鍧楋細agents銆乪nvironments銆乻essions銆乻kills銆乵emorystores銆乿aults銆?- Agent 鍜?Session 鐨勮竟鐣岋細Agent 鏄韩浠斤紝Session 鏄换鍔°€?- 鍥涘眰瑙ｈ€︼細Agent + 娌欑洅銆丆oordinator銆丼ession 璁板繂鏍戙€丼essionStore銆?- 涓ゆ潯涓氬姟 DAG锛氳蒋浠剁爺鍙戝拰 Deep Research銆?
### 2. 灞曠ず Receptionist 鍓嶅彴

```powershell
.\agent-hub.exe --no-sandbox --receptionist
```

寤鸿鐜板満杈撳叆锛?
```text
show tasks
summary
help
```

濡傛灉宸叉湁浠诲姟鐘舵€侊紝鍙互缁х画灞曠ず锛?
```text
task 1
summary 1
why did task 1 stop
```

灞曠ず閲嶇偣锛?
- 鐢ㄦ埛鍏ュ彛鏄?task hall锛屼笉鏄墜鍐?DAG銆?- 鍓嶅彴鑳界湅浠诲姟銆佸睍寮€浠诲姟銆佹憳瑕併€佸彇娑堛€侀噸璺戙€佹浛鎹㈣妭鐐广€?- 杩欒瘉鏄庘€滄帴寰呭憳鈥濅笉鏄函鏂囨。姒傚康銆?
### 3. 灞曠ず杞欢鐮斿彂 DAG 璇佹嵁

鐜板満涓嶄竴瀹氳璺戝畬鏁撮暱娴佺▼锛屽彲浠ュ厛灞曠ず鍙楠屾祴璇曪細

```powershell
E:\go\bin\go.exe test -count=1 ./cmd/hub -run "TestReceptionistApproveSoftwareWorkOrderRuns" -v
```

璁茶В閲嶇偣锛?
- `SoftwareApproval`锛氫粠 task hall `/approve` 杩涘叆 software-watch DAG銆?- `SoftwareMultistage`锛氫袱涓?coding worktree 骞惰锛宺eview 鍚庤繘鍏?integration銆?- `SoftwareFullFlow`锛?6-node fake-harness 杞欢娴佺▼锛岃瘉鏄?intake銆乺epo_scan銆乸lan銆乼ask_split銆佷笁璺紪鐮併€乺eview銆乼est銆乮ntegrate銆乫inal_review銆乻ummarize 鐨?DAG 缁撴瀯銆?- 杩欐槸鏋舵瀯绾?runnable evidence锛屼笉瑕佽瀹冨凡缁忚瘉鏄庣湡瀹?coding/review/test 浜у搧璐ㄩ噺銆?
### 4. 灞曠ず Deep Research DAG 璇佹嵁

```powershell
E:\go\bin\go.exe test -count=1 ./cmd/hub -run "DeepResearch" -v
```

璁茶В閲嶇偣锛?
- 涓夎矾 research branch 骞跺彂銆?- 鍒嗘敮 checkpoint 姹囧叆 synthesize銆?- Markdown report銆乻ource notes銆乵aterial bundle 浣滀负 artifact evidence 鍥炲埌 task summary銆?- 褰撳墠鏄?fake harness smoke锛屼笉鏄?live web/source retrieval 璐ㄩ噺璇佹槑銆?
### 5. 灞曠ず Session 鍜?smartest checkpoint

```powershell
E:\go\bin\go.exe test -count=1 ./cmd/hub ./internal/session -run "Session|Smartest|Fork|Rollback|Clone" -v
```

璁茶В閲嶇偣锛?
- Agent 涓嶄繚瀛樹换鍔＄姸鎬侊紝Session 淇濆瓨浠诲姟涓婁笅鏂囥€?- 鍚屼竴涓?Agent 鍙互鏈夊涓?Session銆?- task hall 鏀寔 fork銆乺ollback銆乧lone-smartest 杩欑被 session-state 鎺у埗銆?
### 6. 灞曠ず token policy 灞€閮ㄥ涔?
```powershell
E:\go\bin\go.exe test -count=1 ./internal/orchestrator ./internal/tokenpolicy ./internal/session -run "TokenPolicy|TokenFeedback|Policy" -v
```

璁茶В閲嶇偣锛?
- 鍘嗗彶 checkpoint metrics 鍙互褰卞搷妯″瀷閫夋嫨銆?- persisted user feedback 鍙互褰卞搷涓嬩竴娆?model selection銆?- `semantic_review` 鍙互璁?recovery 璺宠繃鐩茬洰 retry銆?- 杩欎粛涓嶆槸瀹屾暣 graph-wide token efficiency engine銆?
### 7. 灞曠ず worktree 闅旂鍜屽畨鍏ㄨ竟鐣?
```powershell
E:\go\bin\go.exe test -count=1 ./internal/gitops ./internal/worker -run "Worktree|AutoMerge|Verification" -v
E:\go\bin\go.exe test -count=1 ./internal/tools -run "Symlink|Junction|Workspace|ReadFile|WriteFile" -v
```

璁茶В閲嶇偣锛?
- 杞欢鍊欓€夋敼鍔ㄦ潵鑷殧绂?worktree銆?- AutoMerge 蹇呴』鏈夐潪绌?verification commands銆?- 楠岃瘉澶辫触鎴栧啿绐佷笉浼氭薄鏌撴簮 repo銆?- read_file/write_file 鏈?symlink/reparse-aware workspace confinement銆?
## 鍙€夛細CubeSandbox 鍙ｅ緞

濡傛灉鍙仛榛樿灞曠ず锛屼笉瑕佸惎鍔?live CubeSandbox smoke銆傚彲浠ュ睍绀哄綋鍓嶈瘉鎹竟鐣岋細

```powershell
Get-Content .\docs\CUBESANDBOX-MCP-SMOKE.md
rg -n "CubeSandbox|AGENT_HUB_RUN_CUBESANDBOX|PASS|provisioning controller" .\docs\REVIEW-BASELINE.md
```

鍙互璇达細

- 鍗曟矙鐩?CubeSandbox stdio MCP smoke 宸插湪鏈湴 VM/API 鐜閫氳繃銆?- live two-worker CubeSandbox DAG sibling smoke 鏈?opt-in gate锛屼絾褰撳墠灞曠ず鍖呮病鏈夊畬鏁?PASS transcript銆?- live CubeSandbox cancellation/release smoke 鏈?opt-in gate锛屼絾褰撳墠灞曠ず鍖呮病鏈夊畬鏁?PASS transcript銆?- live CubeSandbox launch provisioning smoke 鏈?opt-in gate锛屼絾褰撳墠灞曠ず鍖呮病鏈夊畬鏁?PASS transcript銆?- launch request 鎺у埗闈㈠彲浠ヨ褰?`launching/launched/admitted/retired/failed`锛屽苟鏈?focused test 瑕嗙洊 registry admission銆乀TL retirement 鍜?destroy hook銆?
涓嶈兘璇达細

- 涓嶈兘璇?two-worker live CubeSandbox 骞跺彂宸茬粡璇佹槑锛岄櫎闈炵幇鍦烘湁瀹屾暣 PASS transcript銆?- 涓嶈兘璇寸湡瀹?CubeSandbox cancellation/release 宸茶瘉鏄庯紝闄ら潪鐜板満鏈夊畬鏁?PASS transcript銆?- 涓嶈兘璇?launch lifecycle status 绛変簬 Docker/CubeSandbox provisioning controller 宸插畬鎴愩€?
濡傛灉鐜板満涓嶅璺戯紝鍙鈥滄祴璇曢棬宸插瓨鍦紝褰撳墠灞曠ず鍖呬笉瀹ｇО宸茶瘉鏄庘€濓紝涓嶈璇粹€滃垰鍒氱幇鍦哄啀娆￠獙璇佲€濄€?
## 灞曠ず鍓嶅仴搴锋鏌?
```powershell
E:\go\bin\go.exe test -count=1 ./...
rg -n "sk-ant-[A-Za-z0-9_-]{20,}|sk-[A-Za-z0-9_-]{20,}|tp-[A-Za-z0-9_-]{20,}|AKIA[0-9A-Z]{16}|-----BEGIN (RSA |OPENSSH |EC |DSA )?PRIVATE KEY-----" -S . -g "!**/.gomodcache/**" -g "!**/.gocache/**"
```

鏈熸湜锛?
- `go test -count=1 ./...` 鍏ㄩ噺閫氳繃銆?- secret scan 娌℃湁杈撳嚭锛宍rg` exit 1 琛ㄧず鏈懡涓€?
## 鐜板満澶辫触鍏滃簳

濡傛灉鏌愪釜闀挎祴璇曟垨鐜娴嬭瘯澶辫触锛屼笉瑕佺‖鎾戙€傚彲浠ュ垏鍒拌瘉鎹枃妗ｅ拰 focused tests锛?
- 杞欢鐮斿彂锛氳窇 `SoftwareApproval|SoftwareMultistage`锛屼笉瑕佸己琛岃窇瀹屾暣 16-node flow銆?- Deep Research锛氬睍绀?`cmd/hub/receptionist_deep_research_test.go` 鍜?focused test 杈撳嚭銆?- CubeSandbox锛氬睍绀哄崟娌欑洅 stdio MCP 鐨勬湰鍦?VM/API 閫氳繃璁板綍銆乼hree live smoke 鐨?opt-in gate銆佷互鍙?launch lifecycle status focused test锛涘鏋滅幇鍦轰笉澶嶈窇锛屼笉璇?live 骞跺彂銆乴ive 鍙栨秷閲婃斁鎴?live provisioning 宸插畬鎴愩€?- CLI锛氬鏋滅幇鍦虹姸鎬佹枃浠舵贩涔憋紝鍙互鍏堣鏄?`memory-stores/receptionist-state.json` 鏄湰鍦版寔涔呯姸鎬侊紝鍐嶇敤 test-local task hall smokes 灞曠ず绋冲畾璺緞銆?
## 涓嶈杩囧害澹版槑

灞曠ず鏃堕伩鍏嶈繖浜涜娉曪細

- 鈥滃畬鏁翠簯绔?managed agents 骞冲彴宸茬粡瀹屾垚銆傗€?- 鈥滃嚑鍗佷釜鐪熷疄瀹瑰櫒宸茬粡鑳芥樇澶滀笉鍋滃伐浣溿€傗€?- 鈥滅湡瀹?CubeSandbox smoke 宸茬粡绛変簬鐢熶骇绾у鍣ㄩ泦缇ゃ€傗€?- 鈥渢oken-efficiency engine 宸插畬鏁村疄鐜般€傗€?- 鈥淒eep Research 宸茶瘉鏄庣湡瀹?web 妫€绱㈠拰鎶ュ憡璐ㄩ噺銆傗€?- 鈥滆蒋浠剁爺鍙?demo 宸茶瘉鏄庣湡瀹炵敓浜х骇浜や粯璐ㄩ噺銆傗€?
鎺ㄨ崘璇存硶锛?
- 鈥滆繖鏄竴涓湰鍦?swarm prototype锛屽凡缁忓叿澶囧墠鍙般€佸伐浣滆鍗曘€丏AG銆丼ession銆亀orktree isolation銆乼oken policy 灞€閮ㄥ涔犲拰澶氭潯 runnable smoke 璇佹嵁銆傗€?- 鈥滄湭璇佹槑鐨勭敓浜х骇鑳藉姏浠嶅啓鍦?`docs/REVIEW-BASELINE.md`锛屾垜浠笉鎶?skipped smoke銆乫ake harness 鎴?YAML 妯℃澘鍖呰鎴愬畬鎴愩€傗€?
## 灞曠ず鏀跺熬

鏈€鍚庡彲浠ヨ繖鏍锋敹锛?
> Agent Hub 鐜板湪鏈€鏈変环鍊肩殑閮ㄥ垎锛屾槸瀹冨凡缁忔妸铚傜兢绯荤粺鐨勫叧閿竟鐣岀珛璧锋潵浜嗭細鎺ュ緟鍛樻帴鍗曪紝Coordinator 鎸囨尌锛孉gent 瀹氫箟韬唤锛孲ession 淇濆瓨浠诲姟锛學orker 浣滀负鏃犵姸鎬佸弻鎵嬫墽琛岋紝浜х墿鍜岃瘉鎹洖鍒?task hall銆傚畠杩樹笉鏄畬鏁翠簯绔?managed agents 骞冲彴锛屼絾瀹冨凡缁忎粠鈥滆亰澶?Agent鈥濊蛋鍒颁簡鈥滃彲瀹¤銆佸彲鎭㈠銆佸彲骞惰鎺ㄨ繘鐨勫伐浣滆鍗曠郴缁熲€濄€?