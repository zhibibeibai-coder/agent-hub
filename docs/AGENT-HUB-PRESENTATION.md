# Agent Hub 鎴愬搧灞曠ず璁茬

## 浣跨敤鏂瑰紡

杩欎唤鏂囨。缁欑幇鍦哄睍绀轰娇鐢ㄣ€俙AGENT-HUB-SHOWCASE.md` 璐熻矗鍛婅瘔浣犳€庝箞璺戝懡浠わ紝杩欎唤璁茬璐熻矗鍛婅瘔浣犳€庝箞璁茶繖涓骇鍝併€?
寤鸿鑺傚锛?
- 3 鍒嗛挓鐗堟湰锛氳绗?1銆?銆?銆?銆? 椤点€?- 8 鍒?10 鍒嗛挓鐗堟湰锛氭寜鍏ㄥ椤哄簭璁诧紝骞跺湪绗?7 椤电┛鎻掑懡浠ゆ紨绀恒€?- 濡傛灉鐜板満缃戠粶銆乂M 鎴栫幆澧冧笉绋冲畾锛屽彧灞曠ず鏈湴娴嬭瘯璇佹嵁锛屼笉璺?live CubeSandbox銆?
## 绗?1 椤碉細涓€鍙ヨ瘽浠嬬粛

鏍囬锛?
```text
Agent Hub锛氫竴涓湁鎺ュ緟鍛樸€佹湁鎸囨尌瀹樸€佹湁璁板繂鏍戙€佹湁娌欑洅鍙屾墜鐨?Agent 铚傜兢宸ヤ綔鍙?```

璁叉硶锛?
> 鎴戝仛鐨勪笉鏄竴涓崟杞亰澶╁姪鎵嬶紝鑰屾槸涓€涓彲浠ラ暱鏈熸帴鍗曘€佹媶浠诲姟銆佹淳瑙掕壊銆佸苟琛屾帹杩涚殑 Agent 铚傜兢宸ヤ綔鍙般€傜敤鎴峰彧闈㈠涓€涓帴寰呭憳锛岃娓呮鐩爣骞舵壒鍑嗚鍒掞紱鍚庨潰鐢?Coordinator 鎷嗘垚 DAG锛屽啀鎶婅妭鐐逛氦缁欎笉鍚?Agent 瑙掕壊鍜?Worker 鎵ц銆?
瑕佺偣锛?
- 鐢ㄦ埛鍏ュ彛鍙湁 Receptionist銆?- Coordinator 鏄ぇ鑴戯紝鍙鍒掑拰娲炬椿銆?- Worker 鏄弻鎵嬶紝璐熻矗鎵ц锛屾渶濂芥棤鐘舵€併€佸彲閿€姣併€?- SessionStore 淇濆瓨鍘嗗彶銆佹鏌ョ偣鍜屾渶鑱槑鐘舵€併€?
## 绗?2 椤碉細涓轰粈涔堟櫘閫氳亰澶?Agent 涓嶅

鏍囬锛?
```text
闀夸换鍔′笉鏄竴娆¤亰澶╄兘瑙ｅ喅鐨?```

璁叉硶锛?
> 鏅€?AI 鑱婂ぉ鑳藉洖绛旈棶棰橈紝涔熻兘鍐欎竴娈典唬鐮侊紝浣嗛暱浠诲姟浼氶亣鍒板嚑涓棶棰橈細涓婁笅鏂囪秺鏉ヨ秺涔憋紝浠诲姟鐘舵€佷笉鍙拷韪紝澶辫触鍚庡緢闅剧煡閬撲粠鍝噷鎭㈠锛屽 Agent 鍗忎綔瀹规槗鍙樻垚椤哄簭瑙掕壊鎵紨銆侫gent Hub 鎯虫妸杩欎簺浜嬪彉鎴愬伐浣滆鍗曪紝鑰屼笉鏄妸鎵€鏈変笢瑗垮杩涗竴涓璇濇銆?
瑕佺偣锛?
- 闀夸换鍔￠渶瑕佺姸鎬侊紝鑰屼笉鏄彧闇€瑕佸洖绛斻€?- 澶氳鑹插崗浣滈渶瑕?DAG锛岃€屼笉鏄『搴忔壆婕斻€?- 杞欢寮€鍙戦渶瑕侀殧绂诲垎鏀拰楠岃瘉闂ㄧ銆?- 鐮旂┒浠诲姟闇€瑕佸垎鏀潗鏂欍€佹潵婧愮瑪璁板拰姹囨€讳骇鐗┿€?
## 绗?3 椤碉細鏍稿績鏋舵瀯

鏍囬锛?
```text
澶ц剳鍜屽弻鎵嬭В鑰?```

鍥剧ず锛?
```text
User
  |
Receptionist / Task Hall
  |
Coordinator / DAG Engine
  |
Worker Pool
  |
Harness + Tools + Sandbox
  |
SessionStore / Memory / Artifacts
```

璁叉硶锛?
> 杩欓噷鏈€閲嶈鐨勮璁℃槸瑙ｈ€︺€侫gent 涓嶆槸鏌愪釜瀹瑰櫒锛學orker 涔熶笉鏄暱鏈熻蹇嗐€侫gent 璐熻矗鈥滄垜鏄皝鈥濓紝Session 璐熻矗鈥滄垜姝ｅ湪鍋氫粈涔堚€濓紝Worker 鎷垮埌 ExecutionSpec 鍚庢墽琛岃妭鐐癸紝鎵ц瀹屾妸缁撴灉銆佷骇鐗┿€佹鏌ョ偣浜ゅ洖绯荤粺銆?
瑕佺偣锛?
- Agent 瀹氫箟韬唤銆乸rompt銆佸伐鍏枫€丮CP 鍜屾妧鑳姐€?- Session 淇濆瓨鍔ㄦ€佷换鍔′笂涓嬫枃銆?- Worker 鎵ц鑺傜偣锛屼笉淇濆瓨闀挎湡璁板繂銆?- SessionStore 鏄彲鎭㈠銆佸彲澶嶅埗銆佸彲鍥炴粴鐨勮蹇嗗眰銆?
## 绗?4 椤碉細managed agents 鍏ā鍧?
鏍囬锛?
```text
浠?managed agents 鍏ā鍧楃湅浜у搧杈圭晫
```

璁叉硶锛?
> 鎴戝弬鑰冪殑鏄?managed agents 鐨勫疄浣撹竟鐣岋細agents銆乪nvironments銆乻essions銆乻kills銆乵emorystores銆乿aults銆傚畠浠笉搴旇娣峰湪涓€璧枫€侫gent 鏄鑹诧紝environment 鏄墽琛岀幆澧冿紝Session 鏄换鍔′笂涓嬫枃锛宻kills 鏄彲鎸傝浇鑳藉姏锛宮emorystore 鏄暱鏈熻蹇嗭紝vault 鏄嚟鎹竟鐣屻€?
瑕佺偣锛?
- `agents`锛氳鑹茶姳鍚嶅唽銆?- `environments`锛歸orktree銆乧ontainer銆丆ubeSandbox銆乂M銆?- `sessions`锛氬悓涓€ Agent 鍙互鍚屾椂璺戝涓换鍔′笂涓嬫枃銆?- `skills`锛氭寜瑙掕壊鎸傝浇鐨勮兘鍔涘寘銆?- `memorystores`锛氭寕鍒?Session 鎴栦换鍔＄殑鐭ヨ瘑搴撱€?- `vaults`锛氬瘑閽ュ拰浠撳簱鍑嵁杈圭晫銆?
## 绗?5 椤碉細鍥涘眰瑙ｈ€?
鏍囬锛?
```text
鍥涘眰瑙ｈ€﹁铚傜兢鍙仮澶嶃€佸彲骞惰銆佸彲瀹¤
```

璁叉硶锛?
> 绗竴灞傛槸 Agent 鍜屾矙鐩掕В鑰︼紝澶ц剳涓嶇洿鎺ユ寔鏈夋墽琛岀幆澧冦€傜浜屽眰鏄?Coordinator 璋冨害锛屽瑙掕壊 Agent 鍙仛鑷繁鐨勮妭鐐广€傜涓夊眰鏄?Session 璁板繂鏍戯紝璁╀换鍔″彲浠?fork銆乺ollback銆乧lone銆傜鍥涘眰鏄?SessionStore锛岃璁板繂涓嶇粦姝诲湪鏈湴杩涚▼鍜?Worker 涓娿€?
瑕佺偣锛?
- Agent + 娌欑洅瑙ｈ€︼細鎬濊€冨拰鎵ц鍒嗗紑銆?- Coordinator 璋冨害锛氫竴涓€绘寚鎸ワ紝澶氫笟鍔¤鑹层€?- Session 璁板繂鏍戯細鏀寔鍒嗗弶銆佸洖婊氥€佸厠闅嗐€?- SessionStore锛氶暱鏈熶繚瀛樻鏌ョ偣銆佽蹇嗐€佷骇鐗╁拰绛栫暐鎸囨爣銆?
## 绗?6 椤碉細涓ゆ潯涓氬姟 DAG

鏍囬锛?
```text
杞欢鐮斿彂鍜?Deep Research 閮芥槸 DAG
```

杞欢鐮斿彂锛?
```text
intake -> repo_scan -> plan -> task_split
  +--> code_A -> review_A -> test_A --+
  +--> code_B -> review_B -> test_B --+-> integrate -> final_review -> summarize
  +--> code_C -> review_C -> test_C --+
```

Deep Research锛?
```text
topic_split
  +--> search_A -> digest_A --+
  +--> search_B -> digest_B --+-> synthesize -> report
  +--> search_C -> digest_C --+
```

璁叉硶锛?
> 杩欎袱鏉℃祦绋嬬殑鍏卞悓鐐规槸锛屾瘡涓妭鐐归兘鍙互浠庡共鍑€涓婁笅鏂囧紑濮嬶紝鏈夎嚜宸辩殑妯″瀷銆佸伐鍏枫€丼ession 鍜屾墽琛岀幆澧冦€傝妭鐐逛箣闂撮潬 DAG 渚濊禆銆佹鏌ョ偣鍜屼骇鐗╀紶閫掞紝涓嶉潬涓€涓秴闀垮璇濈‖鎾戙€?
## 绗?7 椤碉細鐜板満婕旂ず椤哄簭

鏍囬锛?
```text
灞曠ず宸茬粡鑳借窇鐨勫垏鐗?```

鎺ㄨ崘椤哄簭锛?
```powershell
.\agent-hub.exe --no-sandbox --receptionist
E:\go\bin\go.exe test -count=1 ./cmd/hub -run "TestReceptionistApproveSoftwareWorkOrderRuns" -v
E:\go\bin\go.exe test -count=1 ./cmd/hub -run "DeepResearch" -v
E:\go\bin\go.exe test -count=1 ./internal/orchestrator ./internal/tokenpolicy ./internal/session -run "TokenPolicy|TokenFeedback|Policy" -v
E:\go\bin\go.exe test -count=1 ./internal/gitops ./internal/worker -run "Worktree|AutoMerge|Verification" -v
```

璁叉硶锛?
> 鎴戠幇鍦洪噸鐐瑰睍绀哄彲澶嶉獙鐨勬湰鍦拌瘉鎹細task hall 鑳芥帴鍗曞拰绠＄悊浠诲姟锛岃蒋浠剁爺鍙?DAG 鑳介€氳繃 worktree 闅旂娴佽浆锛孌eep Research 鑳借瘉鏄庝笁璺垎鏀拰鎶ュ憡浜х墿锛宼oken policy 鑳界敤鍘嗗彶鍜屽弽棣堝奖鍝嶆ā鍨嬮€夋嫨锛寃orktree gate 鑳芥嫆缁濇湭楠岃瘉鎴栧啿绐佸€欓€夈€?
## 绗?8 椤碉細褰撳墠宸茬粡鑳借浠€涔?
鏍囬锛?
```text
宸茬粡钀藉湴鐨勪骇鍝佸垏鐗?```

鍙互璇达細

- Receptionist task hall 宸茬粡鏈変换鍔″垪琛ㄣ€佽鎯呫€佸鎵广€佸彇娑堛€侀噸璺戙€佹浛鎹€佹憳瑕併€?- DAG ready batch 鏈夊苟琛岃皟搴﹀拰 node run evidence銆?- 杞欢浠诲姟鏈?worktree/branch isolation 鍜?verification-gated clean merge銆?- Session 鎺у埗宸叉湁 fork銆乺ollback銆乧lone-smartest銆?- Token policy 宸叉湁妯″瀷閫夋嫨銆佺敤鎴峰弽棣堛€乺etry 鎶戝埗鍜岄儴鍒?checkpoint 澶嶇敤璇佹嵁銆?- 鍗曟矙鐩?CubeSandbox stdio MCP smoke 宸插湪鏈湴 VM/API 鐜閫氳繃銆?
璁叉硶锛?
> 杩欎簺涓嶆槸鍗曠函鐨勬灦鏋勫浘锛屼粨搴撻噷閮芥湁瀵瑰簲娴嬭瘯鎴?smoke 璇佹嵁銆傚睍绀烘椂鎴戜細浼樺厛璺?focused tests锛屽洜涓哄畠浠洿绋冲畾锛屼篃鏇村鏄撹鏄庢瘡涓兘鍔涚殑杈圭晫銆?
## 绗?9 椤碉細涓嶈兘璇磋繃澶?
鏍囬锛?
```text
杈圭晫姣斿彛鍙烽噸瑕?```

涓嶈兘璇达細

- 瀹屾暣浜戠 managed agents 骞冲彴宸茬粡瀹屾垚銆?- 鍑犲崄涓湡瀹炲鍣ㄥ凡缁忚兘鏄煎涓嶅仠宸ヤ綔銆?- Docker/CubeSandbox provisioning controller 宸插畬鎴愩€?- 瀹屾暣 graph-wide token-efficiency engine 宸插畬鎴愩€?- 鐪熷疄鐢熶骇绾ц蒋浠剁爺鍙戞垨鐪熷疄 web research 璐ㄩ噺宸茬粡璇佹槑銆?
璁叉硶锛?
> 杩欎釜椤圭洰涓€鐩存湁涓€鏉″緢涓ユ牸鐨?review baseline銆俧ake harness銆乻kipped smoke銆乊AML 妯℃澘銆佹枃妗ｆ弿杩帮紝閮戒笉鑳藉綋鎴愮湡瀹炰骇鍝佽瘉鏄庛€傛墍浠ユ垜灞曠ず鐨勬槸鈥滃凡缁忚兘璺戠殑鏈湴 swarm prototype鈥濓紝涓嶆槸鎶婃湭鏉ヨ矾绾垮惞鎴愬凡缁忓畬鎴愩€?
## 绗?10 椤碉細鏀跺熬

鏍囬锛?
```text
浠庤亰澶╁姪鎵嬪埌宸ヤ綔璁㈠崟绯荤粺
```

璁叉硶锛?
> Agent Hub 鐜板湪鏈€鏈変环鍊肩殑鍦版柟锛屾槸瀹冨凡缁忔妸铚傜兢绯荤粺鐨勫叧閿竟鐣岀珛璧锋潵浜嗐€傛帴寰呭憳璐熻矗鎺ュ崟锛孋oordinator 璐熻矗鎸囨尌锛孉gent 瀹氫箟韬唤锛孲ession 淇濆瓨浠诲姟锛學orker 浣滀负鏃犵姸鎬佸弻鎵嬫墽琛岋紝浜х墿鍜岃瘉鎹洖鍒?task hall銆傚畠杩樹笉鏄畬鏁翠簯绔?managed agents 骞冲彴锛屼絾瀹冨凡缁忎粠鈥滀細鑱婂ぉ鈥濆線鈥滆兘鎸佺画宸ヤ綔銆佽兘鎭㈠銆佽兘瀹¤銆佽兘骞惰鎺ㄨ繘鈥濈殑鏂瑰悜杩堣繃鍘讳簡銆?
缁撴潫鍙ワ細

```text
鎴戞兂瑕佺殑涓嶆槸涓€涓洿浼氳亰澶╃殑 Agent锛岃€屾槸涓€濂楄兘鎺ュ崟銆佽兘鍒嗗伐銆佽兘鐣欒瘉鎹€佽兘鎸佺画宸ヤ綔鐨?Agent 铚傜兢銆?```

## Q&A 澶囩瓟

闂細杩欐槸涓嶆槸宸茬粡鑳藉惎鍔ㄥ嚑鍗佷釜鐪熷疄瀹瑰櫒锛?
绛旓細杩樹笉鑳借繖涔堣銆傚綋鍓嶆湁 worker launch request銆乺egistry heartbeat銆乴ifecycle reconcile 绛夋帶鍒堕潰璇佹嵁锛屼篃鏈?sandbox worker 浠ｇ爜绾ц瘉鎹紝浣?Docker/CubeSandbox provisioning controller 杩樻病鏈夊畬鎴愩€?
闂細涓轰粈涔堣鍖哄垎 Agent 鍜?Session锛?
绛旓細Agent 鏄韩浠藉拰鑳藉姏鍖咃紝Session 鏄换鍔′笂涓嬫枃銆傚悓涓€涓?Agent 鍙互鍚屾椂璺戝涓?Session锛岀郴缁熸墠鑳藉鍒躲€佸洖婊氥€佹寫閫夋煇涓渶鑱槑鐨勭姸鎬侊紝鑰屼笉鏄妸璁板繂缁戞鍦ㄤ竴涓繘绋嬮噷銆?
闂細Token efficiency 鍋氬埌浠€涔堢▼搴︼紵

绛旓細褰撳墠鏄眬閮ㄩ棴鐜€傚巻鍙?checkpoint metrics銆佺敤鎴峰弽棣堝彲浠ュ奖鍝嶆ā鍨嬮€夋嫨锛宻emantic_review 鍙互褰卞搷 recovery retry锛岄儴鍒?checkpoint 鍙互澶嶇敤銆備絾瀹屾暣鍥剧骇绛栫暐鍜岃嚜鍔?replacement execution 杩樻病瀹屾垚銆?
闂細涓轰粈涔堝睍绀?fake harness flow锛?
绛旓細fake harness 璇佹槑鐨勬槸 DAG銆佸苟鍙戙€乧heckpoint銆乤rtifact 鍜?task hall 鍙鎬э紝涓嶈瘉鏄庣湡瀹炴ā鍨嬭川閲忋€傜湡瀹炶川閲忛渶瑕佸悗缁?live coding/review/test 鍜?real retrieval demo銆?
闂細CubeSandbox 鍒颁粈涔堢▼搴︼紵

绛旓細鍗曟矙鐩?stdio MCP smoke 鏈夋湰鍦?VM/API 閫氳繃璁板綍锛岃兘璇佹槑鍗曚釜 CubeSandbox 鍒涘缓銆亀orkspace 鍑嗗銆乻tdio MCP bridge 鍜?stop/destroy銆倀wo-worker live CubeSandbox DAG sibling smoke銆佺湡瀹?CubeSandbox cancellation/release smoke銆佷互鍙?launch provisioning smoke 鐩墠鍙繚鐣?opt-in gate锛涘綋鍓嶅睍绀哄寘娌℃湁瀹屾暣 PASS transcript锛屾墍浠ヨ繖涓夋潯鍙兘浣滀负寰呰窇鐨勭幇鍦洪棬妲涳紝涓嶄綔涓哄綋鍓嶆垚鍝佽瘉鎹紝鏇翠笉鑳芥墿灞曟垚瀹屾暣 Docker/CubeSandbox provisioning controller 鎴栫敓浜х骇瀹瑰櫒闆嗙兢銆?