锘? Agent Hub Showcase Pack

杩欎唤鏂囦欢鏄睍绀哄寘鐩綍銆傚畠涓嶆柊澧炰骇鍝佷富寮狅紝鍙憡璇変綘杩欏鏉愭枡鎬庝箞鐢ㄣ€佹瘡浠芥枃妗ｈ礋璐ｄ粈涔堛€佸睍绀哄墠瑕佽窇鍝簺妫€鏌ャ€?

## 涓€鍙ヨ瘽鐗堟湰

Agent Hub 鏄竴涓湰鍦板彲杩愯鐨?Agent 铚傜兢宸ヤ綔鍙?prototype锛氭帴寰呭憳鎺ュ崟锛孋oordinator 鎸囨尌锛孉gent 瀹氫箟韬唤锛孲ession 淇濆瓨浠诲姟锛學orker 浣滀负鏃犵姸鎬佸弻鎵嬪湪闅旂鐜閲屾墽琛岋紝浜х墿鍜岃瘉鎹洖鍒?task hall銆?

## 鎵撳紑椤哄簭

1. `docs/AGENT-HUB-ONE-PAGER.md`
   缁欑涓€娆″惉鐨勪汉鐪嬶紝1 鍒嗛挓鐞嗚В浜у搧銆?2. `docs/AGENT-HUB-SHOWCASE-STATUS.md`
   灞曠ず鍓嶇姸鎬佸揩鐓э紝鍒楀嚭鏈€杩戦獙璇併€佽兘璇村拰涓嶈兘璇淬€?3. `docs/AGENT-HUB-PITCH-DECK.md`
   灞曠ず鎴愬搧鏃剁収鐫€璁诧紝10 椤电粨鏋勶紝閫傚悎姹囨姤銆佸綍灞忓拰璺紨銆?4. `docs/AGENT-HUB-RECORDING-SCRIPT.md`
   5 鍒?8 鍒嗛挓褰曞睆鑴氭湰锛屽寘鍚睆骞曞姩浣溿€佸懡浠ゅ拰杈圭晫璇濇湳銆?5. `docs/AGENT-HUB-PRODUCT-INTRO.md`
   鐢ㄦ潵瀹屾暣璁叉効鏅€佹灦鏋勩€佸綋鍓嶈兘鍔涘拰鏈畬鎴愯竟鐣屻€?6. `docs/AGENT-HUB-ARCHITECTURE-DIAGRAMS.md`
   鐢?Mermaid 鍥捐鍥涘眰瑙ｈ€︺€佷笁灞傝皟搴︺€佷袱鏉?DAG 鍜?token policy銆?7. `docs/AGENT-HUB-DEMO-SCRIPT.md`
   鐜板満鐓х潃璁诧紝鎸夋楠よ窇鍛戒护銆?8. `docs/AGENT-HUB-EVIDENCE-MATRIX.md`
   琚拷闂€滃嚟浠€涔堣繖涔堣鈥濇椂锛岀敤瀹冨鐓ф祴璇曞拰杈圭晫銆?9. `docs/AGENT-HUB-DEMO-OUTPUT-CHECKLIST.md`
   璺戝懡浠ゆ椂鐪嬪畠锛屽揩閫熷垽鏂叧閿?PASS / SKIP / 璇佹嵁琛屻€?10. `docs/AGENT-HUB-SHOWCASE.md`
   鏇磋缁嗙殑 runbook锛屽寘鍚厹搴曡矾绾裤€?11. `docs/AGENT-HUB-PRESENTATION.md`
   璁茬鍜?Q&A銆?12. `docs/AGENT-HUB-ROADMAP.md`
   鍥炵瓟鈥滀笅涓€姝ユ€庝箞鍋氣€濄€?13. `docs/AGENT-HUB-TECHNICAL-OVERVIEW.md`
   鏇撮暱鐨勫伐绋嬫瑙堬紝鍖呭惈鏋舵瀯鍥俱€佺洰褰曠粨鏋勩€佹牳蹇冭兘鍔涘拰鎶€鏈槧灏勩€?14. `docs/REVIEW-BASELINE.md`
   鏈€涓ユ牸鐨勮瘉鎹竟鐣岋紝鍙ｅ緞鍐茬獊鏃朵互瀹冧负鍑嗐€?
## 灞曠ず鍓嶆鏌?
鎺ㄨ崘鐢ㄥ綋鍓嶈繘绋嬬粫杩囨墽琛岀瓥鐣ョ殑鏂瑰紡璺戯紝涓嶉渶瑕佹敼绯荤粺绛栫暐锛?
```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-showcase.ps1
```

蹇€熷楠屽彲浠ヨ烦杩囧叏閲忔祴璇曪紝鍙窇 focused showcase checks锛?
```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-showcase.ps1 -SkipFull
```

瀹屾暣 `check-showcase.ps1`锛氳窇 full default Go test銆乫ocused showcase tests 鍜?secret scan銆?`-SkipFull` 蹇€熷楠岋細璺宠繃 full default Go test锛屽彧璺?focused showcase checks 鍜?secret scan銆?涓ゆ潯鍛戒护閮戒笉鍚敤 live CubeSandbox opt-in smoke銆?
涔熷彲浠ユ墜鍔ㄨ窇锛?
```powershell
cd "<repo-root>"
$env:GOCACHE="$PWD\.gocache"
$env:GOMODCACHE="$PWD\.gomodcache"
go test -count=1 ./...
```

```powershell
rg -n "sk-ant-[A-Za-z0-9_-]{20,}|sk-[A-Za-z0-9_-]{20,}|tp-[A-Za-z0-9_-]{20,}|AKIA[0-9A-Z]{16}|-----BEGIN (RSA |OPENSSH |EC |DSA )?PRIVATE KEY-----" -S . -g "!**/.gomodcache/**" -g "!**/.gocache/**"
```

棰勬湡缁撴灉锛?

- 鍏ㄩ噺 Go 娴嬭瘯閫氳繃銆?
- secret scan 鏃犺緭鍑猴紱`rg` 杩斿洖 exit 1 琛ㄧず娌℃湁鍛戒腑杩欎簺鏄庢枃 key 妯″紡銆?

## 鎺ㄨ崘鐜板満璺嚎

1. 鐢?one-pager 璁?30 绉掑畾浣嶃€?2. 鐢?architecture diagrams 璁插ぇ鑴戝拰鍙屾墜瑙ｈ€︺€?3. 璺?`agent-hub.exe --sessions`锛屽睍绀?session tree銆乻mart snapshot 鍜?agent head pointers銆?4. 璺?software focused test锛屽睍绀鸿蒋浠剁爺鍙?DAG 鍜?worktree evidence銆?5. 璺?Deep Research focused test锛屽睍绀哄苟鍙?research branch 鍜?artifacts銆?6. 璺?Session / Token policy / Worktree / Tool safety focused tests銆?7. 鐢?evidence matrix 鍥炵瓟璇佹嵁闂銆?8. 鐢?roadmap 鏀跺熬锛岃涓嬩竴姝ラ獙鏀跺彛銆?
## 鐜板満鍛戒护鍗?

杩欎簺鍛戒护榛樿涓嶅垱寤?VM锛岄€傚悎鐜板満灞曠ず绋冲畾鍒囩墖锛?

```powershell
cd "<repo-root>"
$env:GOCACHE="$PWD\.gocache"
$env:GOMODCACHE="$PWD\.gomodcache"

.\agent-hub.exe --sessions
go test -count=1 ./cmd/hub -run "SoftwareWorkOrderRuns|DeepResearch" -v
go test -count=1 ./internal/gitops ./internal/worker -run "Worktree|AutoMerge|Verification" -v
go test -count=1 ./internal/orchestrator ./internal/tokenpolicy ./internal/session -run "TokenPolicy|TokenFeedback|Policy" -v
go test -count=1 ./internal/tools -run "Symlink|Junction|Workspace|ReadFile|WriteFile" -v
```

## 鑳借

- 杩欐槸鏈湴鍙繍琛岀殑 swarm prototype銆?
- 宸茬粡鏈?Receptionist / work order / DAG / Session / worktree isolation / token policy 灞€閮ㄥ涔?/ tool safety 鐨勫彲澶嶉獙璇佹嵁銆?- 杞欢鐮斿彂鍜?Deep Research 鏈?test-local 鍨傜洿 smoke銆?- 鍗曟矙鐩?CubeSandbox stdio MCP smoke 鏈夐€氳繃璁板綍銆?- 2026-06-10 鏈湴 VM/API 鐜涓嬶紝live CubeSandbox two-worker銆乧ancellation/release銆乴aunch provisioning 涓夋潯 opt-in gate 鏈?PASS transcript锛岃 `docs/CUBESANDBOX-LIVE-PROOF-20260610.md`銆?
## 涓嶈兘璇?
- 涓嶈兘璇村畬鏁翠簯绔?managed agents 骞冲彴宸茬粡瀹屾垚銆?- 涓嶈兘璇村嚑鍗佷釜鐪熷疄瀹瑰櫒宸茬粡鑳芥樇澶滀笉鍋滃伐浣溿€?- 涓嶈兘璇?live CubeSandbox gate 绛変簬鐢熶骇 worker fleet銆?- 涓嶈兘璇?Docker/CubeSandbox provisioning controller 宸插畬鎴愶紱褰撳墠鍙槸 create/destroy-gated registry admission銆佺敓鍛藉懆鏈熺姸鎬佸拰浠ｇ爜绾?provisioning vertical slice銆?- 涓嶈兘璇村畬鏁?graph-wide token-efficiency engine 宸插畬鎴愩€?- 涓嶈兘璇?fake-harness 杞欢鐮斿彂鎴?Deep Research smoke 宸茶瘉鏄庣湡瀹炵敓浜ц川閲忋€?
## 鍏滃簳璇濇湳

```text
杩欐灞曠ず鐨勬槸宸茬粡鑳借窇銆佽兘鐣欒瘉鎹€佽兘澶嶉獙鐨勬湰鍦拌渹缇ゅ伐浣滃彴鍒囩墖銆傛湭瀹屾垚鐨勭敓浜х骇鑳藉姏浠嶅湪 baseline 閲岋紝涓嶆妸 skipped smoke銆乫ake harness銆乊AML 妯℃澘鎴栧彛澶寸粨璁哄寘瑁呮垚宸插畬鎴愩€?
```
