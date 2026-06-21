# Agent Hub 5-8 鍒嗛挓褰曞睆鑴氭湰

杩欎唤鑴氭湰缁欐垚鍝佸綍灞忕敤锛屽彧璁插綋鍓嶅彲灞曠ず鍒囩墖锛屼笉鎶?roadmap銆乻kipped smoke 鎴?fake harness 璇存垚鐢熶骇璇佹槑銆?
## 0. 寮€褰曞墠鍑嗗

```powershell
cd "E:\claude skill\agent-hub"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-showcase.ps1
```

鏃堕棿绱ф椂鍙互璺戝揩閫熷楠岋細

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-showcase.ps1 -SkipFull
```

瀹屾暣 showcase check 閫氳繃鍚庯紝鎵嶈兘鍦ㄥ綍灞忛噷璇粹€滈粯璁ゆ祴璇曠豢鈥濄€傚彧璺?`-SkipFull` 鏃讹紝鍙兘璇?focused showcase checks 閫氳繃锛屼笉鑳借 full default test 宸插楠屻€?
## 1. 寮€鍦猴紝40 绉?
```powershell
Get-Content .\docs\AGENT-HUB-ONE-PAGER.md
```

```text
Agent Hub 鏄竴涓?Agent 铚傜兢宸ヤ綔鍙般€傜敤鎴峰彧闈㈠涓€涓帴寰呭憳锛岃娓呮鐩爣骞舵壒鍑嗚鍒掞紱鑳屽悗鐢?Coordinator 鎷嗕换鍔°€佹帓 DAG銆佹淳涓嶅悓瑙掕壊锛屽啀鎶婃瘡涓妭鐐逛氦缁欐棤鐘舵€?Worker 鍦ㄩ殧绂荤幆澧冮噷鎵ц銆?鎴戞兂瑙ｅ喅鐨勪笉鏄€淎I 鑳戒笉鑳藉洖绛斾竴鍙ヨ瘽鈥濓紝鑰屾槸鈥淎I 鑳戒笉鑳介暱鏈熴€佸苟琛屻€佸彲鎭㈠鍦版浛鎴戞帹杩涘伐浣溾€濄€?```

## 2. 鏋舵瀯锛? 鍒嗛挓

```powershell
Get-Content .\docs\AGENT-HUB-ARCHITECTURE-DIAGRAMS.md
```

```text
杩欓噷鏈€閲嶈鐨勮璁℃槸澶ц剳鍜屽弻鎵嬭В鑰︺€侰oordinator 鏄ぇ鑴戯紝鍙仛瑙勫垝銆佹媶瑙ｃ€佹淳娲诲拰鎭㈠鍐崇瓥锛沇orker 鏄弻鎵嬶紝鎷垮埌涓€涓槑纭妭鐐瑰悗鎵ц锛屾墽琛屽畬鎶?checkpoint銆乤rtifact 鍜?evidence 浜ゅ洖绯荤粺銆?Agent 璐熻矗鈥滄垜鏄皝鈥濓紝Session 璐熻矗鈥滄垜姝ｅ湪鍋氫粈涔堚€濓紝SessionStore 璐熻矗淇濆瓨浠诲姟璁板繂銆佹鏌ョ偣銆佷骇鐗┿€佸巻鍙叉寚鏍囧拰鐢ㄦ埛鍙嶉銆?```

## 3. 杞欢鐮斿彂 DAG锛? 鍒嗛挓

```powershell
E:\go\bin\go.exe test -count=1 ./cmd/hub -run "TestReceptionistApproveSoftwareWorkOrderRuns" -v
```

```text
PASS 鍚庤锛氳繖鏉℃祴璇曞睍绀鸿蒋浠剁爺鍙戝伐浣滆鍗曚粠 task hall 瀹℃壒鍚庤繘鍏?DAG銆傝蒋浠朵换鍔′笉鏄竴涓暱 prompt锛岃€屾槸 intake銆乺epo scan銆乸lan銆乼ask split銆乧oding銆乺eview銆乼est銆乮ntegration銆乻ummary 杩欐牱鐨勮妭鐐瑰浘銆傚綋鍓嶅彲璇佹槑鐨勬槸 work order銆丏AG銆亀orker path銆乧heckpoint 鍜?task summary 杩欐潯閾捐矾鑳借窇锛屼笉绛変簬鐪熷疄鐢熶骇绾?coding/review/test 璐ㄩ噺宸茶璇佹槑銆?```

## 4. Worktree 闅旂锛? 鍒嗛挓

```powershell
E:\go\bin\go.exe test -count=1 ./internal/gitops ./internal/worker -run "Worktree|AutoMerge|Verification" -v
```

```text
杞欢鍊欓€夋敼鍔ㄦ潵鑷殧绂?worktree 鎴?branch锛岃€屼笉鏄洿鎺ユ薄鏌撲富 workspace銆侫utoMerge 蹇呴』鍏堣窇 verification commands銆傞獙璇佸け璐ユ垨 merge conflict 浼氭嫆缁濆悎骞讹紝婧?repo 淇濇寔骞插噣銆?```

## 5. Deep Research锛?0 绉?
```powershell
E:\go\bin\go.exe test -count=1 ./cmd/hub -run "DeepResearch" -v
```

```text
Deep Research 涔熷彲浠ユ媶鎴?DAG锛氬涓?search branch 骞惰锛屽涓?digest branch 鏁寸悊锛屾渶鍚?synthesize 鐢熸垚 report銆乻ource notes 鍜?material bundle銆?杩欓噷璇佹槑鐨勬槸骞跺彂鍒嗘敮銆乧heckpoint lineage 鍜?artifact visibility锛屼笉璇佹槑鐪熷疄 web research 璐ㄩ噺宸茬粡瀹屾垚銆?```

## 6. Session 鍜?Token Policy锛? 鍒嗛挓

```powershell
.\agent-hub.exe --sessions
E:\go\bin\go.exe test -count=1 ./internal/orchestrator ./internal/tokenpolicy ./internal/session -run "TokenPolicy|TokenFeedback|Policy" -v
```

```text
鍏堢敤 `--sessions` 灞曠ず session tree銆乻mart snapshot 鍜?agent head pointers銆係ession 鏄姩鎬佷换鍔′笂涓嬫枃锛屽悓涓€涓?Agent 鍙互璺戝涓?Session銆係essionStore 淇濆瓨 checkpoint 鍜岀敤鎴峰弽棣堬紝鎵€浠ョ郴缁熷彲浠ョ煡閬撳摢涓姸鎬佹洿鍊煎緱澶嶇敤銆?Token policy 褰撳墠鏄眬閮ㄩ棴鐜細鍘嗗彶 checkpoint metrics 鍜岀敤鎴峰弽棣堝彲浠ュ奖鍝?model override锛宻emantic_review 鍙互鎶戝埗鐩茬洰 recovery retry銆備絾瀹冭繕涓嶆槸瀹屾暣 graph-wide token-efficiency engine銆?```

## 7. 瀹夊叏鍜?CubeSandbox 杈圭晫锛?0 绉?
```powershell
E:\go\bin\go.exe test -count=1 ./internal/tools -run "Symlink|Junction|Workspace|ReadFile|WriteFile" -v
```

```text
宸ュ叿渚т篃鏈夎竟鐣岋細read_file 鍜?write_file 涓嶅彧鍋氬瓧绗︿覆璺緞妫€鏌ワ紝杩樺仛 symlink/reparse-aware workspace confinement銆傚綋鍓?Windows 鐜閲屾枃浠?symlink 娴嬭瘯鍙兘 skip锛屼絾鐩綍 junction/symlink escape 璇诲啓鏈夊疄璇併€?CubeSandbox 瑕佷繚瀹堣銆傚崟娌欑洅 stdio MCP smoke 鏈夋湰鍦?VM/API 閫氳繃璁板綍锛泃wo-worker live CubeSandbox 骞跺彂銆佺湡瀹?cancellation/release銆乴ive provisioning 鍙湁 opt-in gate銆傛病鏈夊畬鏁?PASS transcript锛屽氨涓嶈兘璇村畠浠凡璇佹槑銆?```

## 8. 鏀跺熬锛?0 绉?
```powershell
Get-Content .\docs\AGENT-HUB-EVIDENCE-MATRIX.md
```

```text
Agent Hub 鐜板湪灞曠ず鐨勬槸涓€涓湰鍦板彲杩愯鐨勮渹缇ゅ伐浣滃彴鍒囩墖锛氭帴寰呭憳鎺ュ崟锛孋oordinator 鎸囨尌锛孉gent 瀹氫箟韬唤锛孲ession 淇濆瓨浠诲姟锛學orker 浣滀负鏃犵姸鎬佸弻鎵嬫墽琛岋紝浜х墿鍜岃瘉鎹洖鍒?task hall銆?瀹冭繕涓嶆槸瀹屾暣浜戠 managed agents 骞冲彴锛屼篃涓嶆槸鍑犲崄涓湡瀹炲鍣ㄦ樇澶滀笉鍋滃伐浣滅殑鐢熶骇绯荤粺銆備絾鍏抽敭杈圭晫宸茬粡绔嬭捣鏉ヤ簡锛屼笅涓€姝ュ氨鏄妸 opt-in sandbox銆亀orker provisioning 鍜屾洿瀹屾暣鐨?token policy 缁х画琛ユ垚鐪熷疄浜у搧鑳藉姏銆?```
