# Agent Hub Demo Script

杩欎唤鑴氭湰缁欑幇鍦烘紨绀轰娇鐢ㄣ€傜収鐫€瀹冭锛屽彲浠ュ湪 8 鍒?12 鍒嗛挓鍐呮妸 Agent Hub 鐨勪骇鍝佸畾浣嶃€佹灦鏋勩€佸彲杩愯璇佹嵁鍜岃竟鐣岃娓呮銆?
## 0. 婕旂ず鍓嶇‘璁?
鍏堢‘璁ゅ綋鍓嶇洰褰曪細

```powershell
cd "E:\claude skill\agent-hub"
```

寤鸿鍏堣窇鍋ュ悍妫€鏌ワ細

```powershell
$env:GOCACHE='E:\claude skill\agent-hub\.gocache'
$env:GOMODCACHE='E:\claude skill\agent-hub\.gomodcache'
E:\go\bin\go.exe test -count=1 ./...
```

濡傛灉鍏ㄩ噺娴嬭瘯缁匡紝灏辫繘鍏ュ睍绀恒€傝嫢鍏ㄩ噺娴嬭瘯鐜板満涓嶇ǔ瀹氾紝鏀硅窇鍚庨潰鐨?focused tests锛屽苟璇存槑杩欐槸鏈湴 prototype 鐨勫彲澶嶉獙璇佹嵁璺緞銆?
## 1. 寮€鍦猴紝30 绉?
鎵撳紑锛?
```powershell
Get-Content .\docs\AGENT-HUB-ONE-PAGER.md
```

璁诧細

```text
Agent Hub 鎯冲仛鐨勪笉鏄竴涓洿浼氳亰澶╃殑 Agent锛岃€屾槸涓€濂楄兘闀挎湡鏇挎垜鎺ㄨ繘宸ヤ綔鐨?Agent 铚傜兢銆傜敤鎴峰彧闈㈠涓€涓帴寰呭憳锛岃鍑虹洰鏍囧苟鎵瑰噯璁″垝锛涜儗鍚庣敱 Coordinator 鎷嗕换鍔°€佹帓 DAG銆佽皟搴︿笉鍚岃鑹茬殑 Agent锛屽啀鎶婃瘡涓妭鐐逛氦缁欐棤鐘舵€?Worker 鍦ㄩ殧绂荤幆澧冮噷鎵ц銆?```

鍋滈】鍚庤ˉ涓€鍙ワ細

```text
杩欏绯荤粺鐨勫叧閿笉鏄寮€鑱婂ぉ绐楀彛锛岃€屾槸鎶婂ぇ鑴戝拰鍙屾墜鎷嗗紑銆傚ぇ鑴戝彧璐熻矗瑙勫垝銆佸喅绛栥€佸垎娲惧拰璁板繂锛涘弻鎵嬪彧璐熻矗鍦ㄥ彲閿€姣佺幆澧冮噷鎵ц鑺傜偣銆?```

## 2. 鏋舵瀯鍥撅紝2 鍒嗛挓

鎵撳紑锛?
```powershell
Get-Content .\docs\AGENT-HUB-ARCHITECTURE-DIAGRAMS.md
```

璁测€滀竴鍥惧畾浣嶁€濓細

```text
鐢ㄦ埛鍏ュ彛鏄?Receptionist銆俁eceptionist 鎶婄洰鏍囧彉鎴?work order銆侰oordinator 鏄笉骞叉椿鐨勬寚鎸ュ畼锛屽彧璐熻矗鎷嗕换鍔°€佹帓 DAG銆佹淳瑙掕壊銆俉orker Pool 鎶婅妭鐐规淳缁欐棤鐘舵€?Worker銆俉orker 鎵ц瀹屼互鍚庯紝checkpoint銆乤rtifact銆乶ode run evidence 鍥炲埌 SessionStore銆?```

璁测€滃洓灞傝В鑰︹€濓細

```text
绗竴灞傛槸 Agent 鍜屾矙鐩掕В鑰︼紝Agent 鏄ぇ鑴戯紝娌欑洅鏄弻鎵嬨€?绗簩灞傛槸 Coordinator 璋冨害缂栨帓锛屼竴涓€绘寚鎸ヨ皟搴﹀涓笟鍔?Agent銆?绗笁灞傛槸 Session 璁板繂鏍戯紝鏀寔 fork銆乺ollback銆乧lone 鍜?smartest checkpoint銆?绗洓灞傛槸 SessionStore锛屾妸浠诲姟璁板繂鍜岀瓥鐣ユ寚鏍囨斁鍒版寔涔呭眰锛岃€屼笉鏄粦姝诲湪鏌愪釜 Worker 杩涚▼閲屻€?```

璁?managed agents 鍏ā鍧楋細

```text
杩欏璁捐瀵瑰簲 managed agents 鐨勫叚绫诲疄浣擄細agents銆乪nvironments銆乻essions銆乻kills銆乵emorystores銆乿aults銆侫gent Hub 褰撳墠涓嶆槸浜戠 managed agents 骞冲彴锛屼絾浜у搧杈圭晫鎸夎繖鍏被瀹炰綋鎷嗐€?```

## 3. 杞欢鐮斿彂 flow锛? 鍒嗛挓

璺戯細

```powershell
E:\go\bin\go.exe test -count=1 ./cmd/hub -run "TestReceptionistApproveSoftwareWorkOrderRuns" -v
```

鐪嬪埌 PASS 鍚庤锛?
```text
杩欐潯 focused test 璇佹槑 task hall 瀹℃壒鍚庤兘杩涘叆 software-watch DAG銆傚畠瑕嗙洊 work order銆丏AGEngine銆丳ool銆丟oroutineWorker銆亀orktree evidence 鍜?task summary銆傝蒋浠剁爺鍙戜换鍔′笉鏄竴涓?Agent 浠庡ご鍐欏埌灏撅紝鑰屾槸 intake銆乺epo_scan銆乸lan銆乼ask_split銆佸苟琛?coding銆乺eview銆乼est銆乮ntegration銆乫inal_review銆乻ummarize 杩欐牱鐨?DAG銆?```

杈圭晫瑕佽ˉ锛?
```text
杩欒瘉鏄庣殑鏄灦鏋勭骇 runnable evidence锛屽寘鎷?worktree isolation 鍜?fake-harness 杞欢娴佺▼銆傚畠涓嶈兘琚鎴愮湡瀹炵敓浜х骇 coding銆乺eview銆乼est 璐ㄩ噺宸茬粡琚瘉鏄庛€?```

## 4. Deep Research flow锛? 鍒嗛挓

璺戯細

```powershell
E:\go\bin\go.exe test -count=1 ./cmd/hub -run "DeepResearch" -v
```

鐪嬪埌 PASS 鍚庤锛?
```text
Deep Research 涔熸槸 DAG銆傚涓?research branch 骞跺彂浜х敓 checkpoint锛宻ynthesize 鑺傜偣姹囨€诲垎鏀潗鏂欙紝鏈€鍚庢妸 Markdown report銆乻ource notes銆乵aterial bundle 浣滀负 artifact evidence 鏀惧洖 task summary銆?```

杈圭晫瑕佽ˉ锛?
```text
褰撳墠鏄?fake-harness smoke锛岃瘉鏄庡垎鏀苟鍙戙€乧heckpoint lineage 鍜?artifact visibility锛屼笉璇佹槑鐪熷疄 web/source retrieval 璐ㄩ噺銆?```

## 5. Session 鍜?smartest checkpoint锛? 鍒嗛挓

璺戯細

```powershell
E:\go\bin\go.exe test -count=1 ./cmd/hub ./internal/session -run "Session|Smartest|Fork|Rollback|Clone" -v
```

璁诧細

```text
Agent 鏄韩浠斤紝Session 鏄换鍔°€備竴涓?Agent 鍙互鍚屾椂璺戝涓?Session銆係essionStore 璁板綍 checkpoint锛岃绯荤粺鍙互 fork 涓€涓ソ鐘舵€併€乺ollback 鍒板彲闈犵姸鎬侊紝鎴栬€?clone 褰撳墠鏈€鑱槑鐨勭姸鎬佺粰鏂颁换鍔°€?```

## 6. Token policy锛? 鍒嗛挓

璺戯細

```powershell
E:\go\bin\go.exe test -count=1 ./internal/orchestrator ./internal/tokenpolicy ./internal/session -run "TokenPolicy|TokenFeedback|Policy" -v
```

璁诧細

```text
Token efficiency 涓嶅彧鏄褰?token銆傚綋鍓嶇涓€鐗堝眬閮ㄧ瓥鐣ヨ兘娑堣垂鍘嗗彶 checkpoint metrics 鍜岀敤鎴峰弽棣堬紝褰卞搷 ModelOverride锛屼篃鑳界敤 semantic_review 鎶戝埗鐩茬洰 recovery retry銆?```

杈圭晫瑕佽ˉ锛?
```text
杩欒繕涓嶆槸瀹屾暣 graph-wide token-efficiency engine銆傝嚜鍔?replacement execution 鍜屽畬鏁?checkpoint policy orchestration 浠嶆湭瀹屾垚銆?```

## 7. worktree isolation 鍜屽伐鍏峰畨鍏紝1 鍒嗛挓

璺戯細

```powershell
E:\go\bin\go.exe test -count=1 ./internal/gitops ./internal/worker -run "Worktree|AutoMerge|Verification" -v
E:\go\bin\go.exe test -count=1 ./internal/tools -run "Symlink|Junction|Workspace|ReadFile|WriteFile" -v
```

璁诧細

```text
杞欢鍊欓€夋敼鍔ㄦ潵鑷殧绂?worktree銆侫utoMerge 蹇呴』鏈夐潪绌?verification commands銆傞獙璇佸け璐ユ垨鍐茬獊涓嶄細姹℃煋婧?repo銆傚伐鍏蜂晶鐨?read_file 鍜?write_file 涔熶粠鍗曠函璺緞瀛楃涓叉鏌ュ崌绾у埌浜?symlink/reparse-aware workspace confinement銆?```

濡傛灉鏂囦欢 symlink 娴嬭瘯 skip锛岃ˉ涓€鍙ワ細

```text
褰撳墠 Windows 鐜鍙兘璺宠繃鏂囦欢 symlink 娴嬭瘯锛屼絾鐩綍 symlink/junction escape 璇诲啓娴嬭瘯鏄綋鍓嶅疄璇併€?```

## 8. CubeSandbox 鍙ｅ緞锛?0 绉?
璁诧細

```text
CubeSandbox 杩欓噷瑕佷繚瀹堣銆傚崟娌欑洅 stdio MCP smoke 宸叉湁鏈湴 VM/API 閫氳繃璁板綍銆倀wo-worker live CubeSandbox DAG sibling smoke銆佺湡瀹?cancellation/release 鍜?live provisioning 鐩墠鍙湁 opt-in gate锛屾病鏈夊畬鏁?PASS transcript 灏变笉鑳借宸茶瘉鏄庛€?```

涓嶈鐜板満涓存椂璺?live parallel smoke锛岄櫎闈炲凡缁忓噯澶囧ソ鐪熷疄 `CUBE_API_URL`銆乣CUBE_TEMPLATE_ID` 鍜屽畬鏁?PASS 杈撳嚭鐣欐。銆?
## 9. 鏀跺熬锛?0 绉?
璁诧細

```text
Agent Hub 鐜板湪鏈€鏈変环鍊肩殑鍦版柟锛屾槸瀹冨凡缁忔妸铚傜兢绯荤粺鐨勫叧閿竟鐣岀珛璧锋潵浜嗭細鎺ュ緟鍛樻帴鍗曪紝Coordinator 鎸囨尌锛孉gent 瀹氫箟韬唤锛孲ession 淇濆瓨浠诲姟锛學orker 浣滀负鏃犵姸鎬佸弻鎵嬫墽琛岋紝浜х墿鍜岃瘉鎹洖鍒?task hall銆?```

鏈€鍚庝竴鍙ワ細

```text
瀹冭繕涓嶆槸瀹屾暣浜戠 managed agents 骞冲彴锛屼絾宸茬粡浠庘€滀細鑱婂ぉ鈥濆線鈥滆兘鎺ュ崟銆佽兘鍒嗗伐銆佽兘鐣欒瘉鎹€佽兘鎭㈠銆佽兘骞惰鎺ㄨ繘鈥濈殑鏂瑰悜璧拌繃鍘讳簡銆?```

## 鐜板満鍏滃簳

- 濡傛灉鍏ㄩ噺娴嬭瘯澶辫触锛屽厛璺?focused tests锛屽睍绀哄眬閮ㄨ瘉鎹€?- 濡傛灉 CubeSandbox 鐜涓嶇ǔ锛屼笉璺?live smoke锛屽彧灞曠ず baseline 杈圭晫銆?- 濡傛灉鏈変汉闂€滄槸涓嶆槸宸茬粡鑳藉嚑鍗佷釜瀹瑰櫒鏄煎涓嶅仠宸ヤ綔鈥濓紝鍥炵瓟锛氳繖鏄洰鏍囧舰鎬侊紝褰撳墠璇佹嵁杩樻病鏈夊埌杩欎釜鍙ｅ緞銆?- 濡傛灉鏈変汉闂€滄槸涓嶆槸瀹屾暣 token engine鈥濓紝鍥炵瓟锛氬綋鍓嶆槸 model override銆乽ser feedback銆乻emantic_review 鐨勫眬閮ㄩ棴鐜紝涓嶆槸瀹屾暣 graph-wide engine銆?