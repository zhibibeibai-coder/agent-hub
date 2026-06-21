# Agent Hub 灞曠ず鐗?Pitch Deck

> 鐢ㄩ€旓細缁欑幇鍦哄睍绀恒€佽矾婕斻€佹眹鎶ュ拰褰曞睆浣跨敤銆傚畠鍙褰撳墠鎴愬搧鍒囩墖锛屼笉鎶?roadmap 褰撴垚宸茬粡瀹屾垚銆?
## 1. 灏侀潰

```text
Agent Hub
涓€涓湁鎺ュ緟鍛樸€佹湁鎸囨尌瀹樸€佹湁璁板繂鏍戙€佹湁娌欑洅鍙屾墜鐨?Agent 铚傜兢宸ヤ綔鍙?```

寮€鍦鸿娉曪細

> 鎴戞兂鍋氱殑涓嶆槸涓€涓洿浼氳亰澶╃殑 Agent锛岃€屾槸涓€濂楄兘鎺ュ崟銆佽兘鍒嗗伐銆佽兘鐣欒瘉鎹€佽兘鎭㈠銆佽兘骞惰鎺ㄨ繘鐨?Agent 铚傜兢銆傜敤鎴峰彧闇€瑕侀潰瀵逛竴涓帴寰呭憳锛涚洰鏍囨€佹槸鑳屽悗澶氫釜 Agent 鍜?Worker 鐢辩郴缁熻皟搴︼紝鏈潵鍙互鎵╁睍鍒版洿澶х殑铚傜兢銆?
## 2. 闂

鏅€氳亰澶?Agent 寰堥€傚悎鐭换鍔★紝浣嗛暱浠诲姟浼氬け鎺э細

- 涓婁笅鏂囪秺鏉ヨ秺闀匡紝浠诲姟鐘舵€佽秺鏉ヨ秺闅捐拷韪€?- 澶氳鑹插崗浣滅粡甯稿彧鏄『搴忔壆婕旓紝涓嶆槸鐪熷苟琛屻€?- 澶辫触鍚庝笉鐭ラ亾璇ラ噸璇曘€佸洖婊氥€佹浛鎹㈣妭鐐癸紝杩樻槸鏆傚仠绛変汉鍒ゆ柇銆?- 杞欢寮€鍙戝拰娴嬭瘯闇€瑕侀殧绂荤幆澧冿紝涓嶈兘鎶婃墍鏈夋敼鍔ㄥ爢杩涗富 workspace銆?- 涓嶅悓鑺傜偣閫傚悎涓嶅悓妯″瀷銆佸伐鍏枫€佹妧鑳藉拰璁板繂鐘舵€併€?
涓€鍙ヨ瘽锛?
> 闀夸换鍔′笉鏄竴娆¤亰澶╄兘瑙ｅ喅鐨勶紝瀹冮渶瑕佷竴涓伐浣滆鍗曠郴缁熴€?
## 3. 鏍稿績鎯虫硶

Agent Hub 鐨勬牳蹇冩槸瑙ｈ€﹀ぇ鑴戝拰鍙屾墜銆?
```text
澶ц剳锛氳鍒掋€佹媶瑙ｃ€佸喅绛栥€佹淳娲汇€佽蹇?鍙屾墜锛氬啓鏂囦欢銆佽窇鍛戒护銆佽皟鐢ㄥ伐鍏枫€佹墽琛屾祴璇?```

澶ц剳涓嶇洿鎺ョ粦姝绘墽琛岀幆澧冿紝鍙屾墜涔熶笉淇濆瓨闀挎湡璁板繂銆傛瘡涓?Worker 鎷垮埌涓€涓槑纭妭鐐瑰悗鎵ц骞跺洖浼犵粨鏋溿€佹鏌ョ偣鍜岃瘉鎹紱褰撳墠宸查獙璇?worktree 闅旂銆乫ake sandbox 璇佹嵁鍜?opt-in sandbox gate锛岀洰鏍囨槸缁х画鎵╁睍鍒版洿瀹屾暣鐨勫鍣ㄦ垨 VM worker fleet銆?
## 4. 浜у搧鍏ュ彛

鐢ㄦ埛鍙潰瀵?Receptionist锛?
```text
鐢ㄦ埛鎻愬嚭鐩爣
  -> Receptionist 鍒涘缓 work order
  -> Coordinator 鎷嗘垚 DAG
  -> 鐢ㄦ埛鎵瑰噯鏁村璁″垝
  -> Worker 骞惰鎵ц鑺傜偣
  -> task hall 灞曠ず杩涘害銆佷骇鐗┿€佸け璐ュ拰涓嬩竴姝ュ姩浣?```

杩欒鐢ㄦ埛鏈潵涓嶉渶瑕佺洿鎺ョ鐞嗗涓?Agent銆佸涓粓绔拰涓€鍫嗕笂涓嬫枃鍒嗘敮銆傚墠鍙板彧鏈変竴涓帴寰呭憳锛屽悗鍙版槸铚傜兢銆?
## 5. 鍥涘眰鏋舵瀯

Agent Hub 鐨勫洓灞傝В鑰︼細

- Agent + 娌欑洅瑙ｈ€︼細Agent 鏄ぇ鑴戯紝娌欑洅鏄彲閿€姣佺殑鍙屾墜銆?- Coordinator 璋冨害缂栨帓锛氫竴涓€绘寚鎸ユ媶浠诲姟銆佹帓 DAG銆佹淳瑙掕壊銆?- Session 璁板繂鏍戯細鍚屼竴涓?Agent 鍙互璺戝涓?Session锛屼换鍔″彲浠?fork銆乺ollback銆乧lone銆?- SessionStore 鎸佷箙璁板繂锛氫繚瀛樻鏌ョ偣銆佷骇鐗┿€佺敤鎴峰弽棣堛€佹ā鍨嬭〃鐜板拰鍘嗗彶璇佹嵁銆?
浜у搧璇█锛?
> Agent 璐熻矗鎴戞槸璋侊紝Session 璐熻矗鎴戝湪鍋氫粈涔堬紝Worker 璐熻矗鎶婅繖涓€浠朵簨鍋氬畬銆?
## 6. 杞欢鐮斿彂 DAG

杞欢鐮斿彂涓嶆槸涓€涓暱 prompt锛岃€屾槸涓€鏉″苟琛屼换鍔″浘锛?
```text
intake -> repo_scan -> plan -> task_split
  +-> code_A -> review_A -> test_A --+
  +-> code_B -> review_B -> test_B --+-> integrate -> final_review -> summarize
  +-> code_C -> review_C -> test_C --+
```

褰撳墠鍙睍绀虹偣锛?
- 缂栫爜鑺傜偣鍙互鍦ㄧ嫭绔?worktree / branch 閲屾墽琛屻€?- 鍊欓€夋敼鍔ㄥ繀椤婚€氳繃 verification command 鎵嶈兘 clean merge銆?- 楠岃瘉澶辫触鎴?merge conflict 涓嶆薄鏌撴簮浠撳簱銆?- task hall 鑳界湅鍒拌妭鐐硅繍琛屻€乧heckpoint銆乤rtifact 鍜?worktree evidence銆?
## 7. Deep Research DAG

Deep Research 涔熷彲浠ユ媶鎴愬苟琛屽垎鏀細

```text
topic_split
  +-> search_A -> digest_A --+
  +-> search_B -> digest_B --+-> synthesize -> report -> materials
  +-> search_C -> digest_C --+
```

褰撳墠鍙睍绀虹偣锛?
- 澶氫釜 research branch 鍙互骞惰鎺ㄨ繘銆?- 鍒嗘敮 checkpoint 浼氳繘鍏?synthesize 鑺傜偣銆?- 鏈€缁堜骇鍑?Markdown report銆乻ource notes 鍜?material bundle銆?- 杩欒瘉鏄庣殑鏄灦鏋勬祦杞拰浜х墿娌夋穩锛屼笉绛夊悓浜庣湡瀹?web research 璐ㄩ噺宸茬粡瀹屾垚銆?
## 8. 褰撳墠鎴愬搧鍒囩墖

鍙互灞曠ず鐨勮兘鍔涳細

- Receptionist task hall锛氫换鍔″垪琛ㄣ€佸鎵广€佸彇娑堛€侀噸璺戙€佹浛鎹€佹憳瑕併€丼ession 鎿嶄綔銆?- DAG 骞惰璋冨害锛歳eady batch 骞跺彂鎵ц骞惰褰?node run evidence銆?- Worktree isolation锛氱湡瀹炰复鏃?git repo 娴嬭瘯瑕嗙洊 clean merge銆侀獙璇佸け璐ユ嫆缁濄€佸啿绐佹嫆缁濄€?- Worker path锛歅ool.Dispatch 鑳借 harness 鍦ㄩ殧绂?worktree 涓墽琛屽苟鍥炲啓 WorktreeReport銆?- Token policy 灞€閮ㄩ棴鐜細鍘嗗彶 checkpoint metrics 鍜岀敤鎴峰弽棣堣兘褰卞搷 model override锛宻emantic_review 鑳芥姂鍒剁洸鐩?retry銆?- Tool safety锛歳ead_file / write_file 宸叉湁 lexical + symlink/reparse-aware workspace confinement銆?- 鍗曟矙鐩?CubeSandbox stdio MCP smoke 鏈夋湰鍦?VM/API 閫氳繃璁板綍銆?
## 9. 璇佹嵁杈圭晫

灞曠ず鏃朵笉瑕佽杩囧ご锛?
- 涓嶈兘璇村畬鏁翠簯绔?managed agents 骞冲彴宸茬粡瀹屾垚銆?- 涓嶈兘璇村嚑鍗佷釜鐪熷疄瀹瑰櫒宸茬粡鑳芥樇澶滀笉鍋滃伐浣溿€?- 涓嶈兘璇?two-worker live CubeSandbox 骞跺彂宸茶瘉鏄庯紝闄ら潪鏈夊畬鏁?opt-in PASS transcript銆?- 涓嶈兘璇寸湡瀹?CubeSandbox cancellation/release 宸茶瘉鏄庯紝闄ら潪鏈夊畬鏁?opt-in PASS transcript銆?- 涓嶈兘璇?Docker/CubeSandbox provisioning controller 宸插畬鎴愩€?- 涓嶈兘璇村畬鏁?graph-wide token-efficiency engine 宸插畬鎴愩€?- 涓嶈兘鎶?fake harness 杞欢鐮斿彂鎴?Deep Research smoke 璇存垚鐪熷疄鐢熶骇璐ㄩ噺璇佹槑銆?
涓€鍙ヨ瘽锛?
> 鐜板湪灞曠ず鐨勬槸鏈湴鍙繍琛岀殑铚傜兢宸ヤ綔鍙版灦鏋勫垏鐗囷紝涓嶆槸宸茬粡涓婄嚎鐨勪簯绔叏鑷姩鍛樺伐鍥㈤槦銆?
## 10. 鏀跺熬

Agent Hub 鐨勬柟鍚戯紝鏄妸 AI 浠庘€滃崟娆″璇濃€濇帹杩涘埌鈥滃彲缂栨帓鐨勪换鍔＄郴缁熲€濄€?
瀹冩妸鐢ㄦ埛鐩爣鍙樻垚 work order锛屾妸 work order 鎷嗘垚 DAG锛屾妸 DAG 鑺傜偣浜ょ粰涓嶅悓 Agent 鍜?Worker锛屾妸缁撴灉娌夋穩杩?SessionStore锛屽啀璁╁巻鍙叉寚鏍囧拰鐢ㄦ埛鍙嶉褰卞搷涓嬩竴娆¤皟搴︺€?
缁撴潫鍙ワ細

```text
鎴戞兂瑕佺殑鏄細鍙涓€涓帴寰呭憳涓嬩护锛岃儗鍚庣殑 Agent 铚傜兢灏辫兘寮傛鍗忎綔銆佹寔缁帹杩涖€侀殢鏃舵仮澶嶃€佷笉鏂骇鍑恒€?```
