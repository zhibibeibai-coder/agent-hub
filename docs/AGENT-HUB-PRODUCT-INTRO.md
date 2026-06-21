# Agent Hub 铚傜兢宸ヤ綔鍙颁骇鍝佷粙缁嶄功

> 灞曠ず鐗?v1銆傜洰鏍囨槸鎶婇」鐩鎴愪竴涓彲鐞嗚В銆佸彲婕旂ず銆佽竟鐣屾竻妤氱殑鎴愬搧鍒囩墖锛岃€屼笉鏄户缁爢寮€鍙戠粏鑺傘€?
## 1. 浜у搧涓€鍙ヨ瘽

Agent Hub 鏄竴涓潰鍚戦暱浠诲姟鐨?Agent 铚傜兢宸ヤ綔鍙般€?
鐢ㄦ埛鍙渶瑕佸涓€涓帴寰呭憳璇存竻妤氱洰鏍囷紝绯荤粺灏变細鎶婄洰鏍囧彉鎴愬伐浣滆鍗曪紝鐢?Coordinator 鎷嗚В浠诲姟銆佽鍒?DAG銆佸垎娲句笉鍚岃鑹茬殑 Agent锛屽啀鎶婃瘡涓妭鐐逛氦缁欐棤鐘舵€?Worker 鍦ㄩ殧绂荤幆澧冮噷鎵ц銆傛墽琛岀粨鏋溿€佹鏌ョ偣銆佷骇鐗╁拰澶辫触璇佹嵁閮戒細鍥炲埌 task hall锛屾柟渚跨敤鎴烽殢鏃舵煡鐪嬨€佸彇娑堛€侀噸璺戙€佹浛鎹㈡垨鎬荤粨銆?
瀹冭瑙ｅ喅鐨勪笉鏄€淎I 鑳戒笉鑳藉洖绛斾竴鍙ヨ瘽鈥濓紝鑰屾槸鈥淎I 鑳戒笉鑳藉儚涓€鏀洟闃熶竴鏍凤紝闀挎湡銆佸苟琛屻€佸彲鎭㈠鍦版浛鎴戞帹杩涘伐浣溾€濄€?
## 2. 鐢ㄦ埛鐪嬪埌鐨勪綋楠?
鐞嗘兂浜や簰闈炲父绠€鍗曪細

```text
鐢ㄦ埛锛氬府鎴戞妸杩欎釜浠撳簱鍋氭垚 session-aware sandbox worker 鏋舵瀯銆?
Receptionist锛氭垜浼氬垱寤轰竴涓蒋浠剁爺鍙戝伐浣滆鍗曘€?璁″垝鍖呮嫭闇€姹傛緞娓呫€佷粨搴撴壂鎻忋€佹柟妗堣璁°€佸苟琛岀紪鐮併€丷eview銆佹祴璇曘€侀泦鎴愬拰鎬荤粨銆?杩欎釜浠诲姟浼氬垱寤洪殧绂?worktree锛岃繍琛岄獙璇佸懡浠わ紝骞惰褰曟瘡涓妭鐐圭殑妫€鏌ョ偣銆?鏄惁鎵瑰噯寮€濮嬶紵

鐢ㄦ埛锛氭壒鍑嗐€?
Agent Hub锛氫换鍔″凡鍚姩銆備綘鍙互闅忔椂鏌ョ湅杩涘害銆佸彇娑堜换鍔°€佹浛鎹㈣妭鐐广€侀噸璺戝け璐ュ垎鏀垨鎬荤粨褰撳墠缁撴灉銆?```

鐢ㄦ埛涓嶉渶瑕佽嚜宸辩鐞嗗涓鑹层€佸涓垎鏀拰澶氫釜缁堢绐楀彛銆傚墠鍙板彧鏈変竴涓帴寰呭憳锛屽悗鍙版槸涓€濂楀彲浠ユ媶浠诲姟銆佹淳瑙掕壊銆佷繚瀛樼姸鎬併€佹仮澶嶆墽琛岀殑铚傜兢璋冨害绯荤粺锛涙湭鏉ュ畠鍙互鎵╁睍鍒版洿澶х殑 Agent / Worker 闃熷垪銆?
## 3. 涓轰粈涔堜笉鏄櫘閫氳亰澶?Agent

鏅€氳亰澶?Agent 鍦ㄧ煭浠诲姟閲屽緢鑸掓湇锛屼絾涓€鏃﹁繘鍏ヨ蒋浠跺紑鍙戙€佹繁搴﹁皟鐮斻€侀暱鏂囨。銆佸鏉傛祴璇曡繖绫婚暱浠诲姟锛岄棶棰樹細寰堝揩鏆撮湶锛?
- 涓婁笅鏂囪秺鏉ヨ秺闀匡紝浠诲姟鐘舵€佽秺鏉ヨ秺涔便€?- 澶氳鑹插崗浣滃線寰€鍙槸涓€涓ā鍨嬮『搴忔壆婕斿涓鑹诧紝涓嶆槸鐪熷苟琛屻€?- 澶辫触鍚庡緢闅惧垽鏂簲璇ラ噸璇曘€佸洖婊氥€佹浛鎹㈣妭鐐癸紝杩樻槸浜ょ粰鐢ㄦ埛鍐崇瓥銆?- 杞欢寮€鍙戝拰娴嬭瘯闇€瑕侀殧绂诲伐浣滃尯锛屼笉鑳芥妸鎵€鏈変慨鏀归兘鍫嗗湪涓?workspace銆?- 涓嶅悓浠诲姟鑺傜偣鍙兘閫傚悎涓嶅悓妯″瀷銆佷笉鍚屽伐鍏枫€佷笉鍚岃蹇嗙姸鎬併€?
Agent Hub 鐨勬牳蹇冨洖绛旀槸锛氭妸鈥滄€濊€冣€濆拰鈥滄墽琛屸€濇媶寮€銆?
澶ц剳鍙礋璐ｈ鍒掋€佸喅绛栥€佹淳娲诲拰璁板繂锛涘弻鎵嬪彧璐熻矗鍦ㄩ殧绂荤幆澧冮噷瀹屾垚涓€涓槑纭妭鐐广€傚弻鎵嬪彲浠ラ攢姣侊紝澶ц剳鍙互澶嶇洏锛屼换鍔＄姸鎬佸彲浠ュ瓨妗ｃ€?
## 4. 鏍稿績浜у搧杈圭晫

Agent Hub 鐨勬灦鏋勫洿缁曞叚绫诲疄浣撳睍寮€锛?
| 瀹炰綋 | 浜у搧鍚箟 |
| --- | --- |
| Agent | 瑙掕壊韬唤锛屽畾涔?prompt銆佹ā鍨嬪亸濂姐€佸伐鍏锋潈闄愩€丮CP 鏈嶅姟鍜屾妧鑳介泦銆?|
| Environment | 鎵ц鐜锛屽綋鍓嶅彲灞曠ず worktree 闅旂銆乫ake sandbox 娴嬭瘯鍜屽崟娌欑洅 CubeSandbox smoke锛涘鍣ㄦ垨 VM worker fleet 鏄悗缁洰鏍囥€?|
| Session | 鍔ㄦ€佷换鍔′笂涓嬫枃锛岃褰曟煇涓?Agent 姝ｅ湪鍋氫粈涔堛€?|
| Skill | 鍙寕杞借兘鍔涳紝渚嬪缂栫爜銆丷eview銆佹祴璇曘€佹绱€佹枃妗ｃ€丳PT銆?|
| MemoryStore | 闀挎湡璁板繂鍜岀煡璇嗗簱锛屾寕鍒颁换鍔℃垨 Session锛岃€屼笉鏄粦姝诲湪 Agent 鏈綋銆?|
| Vault | 鍑嵁杈圭晫锛岃礋璐?Git SSH銆丄PI Key銆佺鏈変粨搴撹闂瓑鏁忔劅鑳藉姏銆?|

杩欏叚绫昏竟鐣屽搴?`agents`銆乣environments`銆乣sessions`銆乣skills`銆乣memorystores`銆乣vaults` 杩欏 managed-agents 浜у搧璇箟銆傚綋鍓嶅睍绀虹増鏄湪鏈湴鎶婅繖浜涜竟鐣屽仛鎴愬彲杩愯鍒囩墖锛屼笉绛変簬浜戠 managed agents API 鎴栧畬鏁存墭绠″钩鍙板凡缁忓畬鎴愩€?
杩欓噷鏈€閲嶈鐨勮鑹叉槸 Coordinator銆侰oordinator 涓嶅共娲伙紝瀹冩槸鎸囨尌瀹橈細鎷嗕换鍔°€佹帓渚濊禆銆侀€夎鑹层€佹淳 Worker銆侀€夋嫨鎭㈠鐐癸紝骞跺喅瀹氫粈涔堟椂鍊欓噸璇曘€佸洖婊氥€佹浛鎹㈡垨鏆傚仠绛夊緟鐢ㄦ埛鍒ゆ柇銆?
## 5. 鍥涘眰瑙ｈ€︽灦鏋?
### 绗竴灞傦細Agent 鍜屾矙鐩掕В鑰?
Agent 鏄ぇ鑴戯紝娌欑洅鏄弻鎵嬨€?
澶ц剳璐熻矗鐞嗚В鐩爣銆佽鍒掕矾寰勩€佽瘎浼扮粨鏋滐紱鍙屾墜璐熻矗鍐欐枃浠躲€佽窇鍛戒护銆佽皟鐢ㄥ伐鍏枫€佹墽琛屾祴璇曘€傚弻鎵嬩笉淇濆瓨闀挎湡璁板繂锛岀敤瀹屽嵆鍙噴鏀俱€傝繖鏍锋墽琛岀幆澧冪殑鑴忕姸鎬佷笉浼氭薄鏌撳喅绛栭€昏緫锛孉gent 鐨勯暱鏈熺姸鎬佷篃涓嶄細琚煇涓复鏃跺伐浣滃尯銆佹矙鐩掓垨鏈潵瀹瑰櫒缁戜綇銆?
### 绗簩灞傦細Coordinator 璋冨害缂栨帓

绯荤粺閲囩敤鈥? 涓€绘寚鎸?+ 澶氫釜涓氬姟 Agent鈥濈殑妯″紡銆?
Coordinator 璐熻矗鎶婄敤鎴风洰鏍囨媶鎴?DAG銆備骇鍝?Agent 鏄庣‘闇€姹傦紝鏋舵瀯 Agent 璁捐鏂规锛岀紪鐮?Agent 瀹炵幇鍔熻兘锛孯eview Agent 妫€鏌ヨ川閲忥紝娴嬭瘯 Agent 楠岃瘉缁撴灉锛屾枃妗?Agent 娌夋穩鐭ヨ瘑銆傛瘡涓?Agent 涓撴敞鑷繁鐨勮妭鐐癸紝Coordinator 璐熻矗鐪嬪叏灞€銆?
### 绗笁灞傦細Session 璁板繂鏍?
Agent 璐熻矗鈥滄垜鏄皝鈥濓紝Session 璐熻矗鈥滄垜姝ｅ湪鍋氫粈涔堚€濄€?
鍚屼竴涓?Agent 鍙互鍚屾椂璺戝涓?Session锛氫竴涓湪淇?bug锛屼竴涓湪鍐欐枃妗ｏ紝涓€涓湪鍋氳皟鐮斻€傛瘡鏉?Session 閮芥湁鐙珛涓婁笅鏂囥€佹鏌ョ偣銆佷骇鐗╁拰鍘嗗彶璁板綍銆備换鍔¤蛋鍋忔椂鍙互 rollback锛屽嚭鐜版柊鏂瑰悜鏃跺彲浠?fork锛屾煇涓姸鎬佺壒鍒ソ鏃跺彲浠?clone 缁欐柊浠诲姟銆?
### 绗洓灞傦細SessionStore 鎸佷箙璁板繂

鏈€缁堢ǔ瀹氱殑璧勪骇涓嶆槸鏌愪釜 Worker锛屼篃涓嶆槸鏌愪釜姝ｅ湪杩愯鐨勮繘绋嬶紝鑰屾槸 SessionStore 閲岀殑浠诲姟璁板繂銆?
SessionStore 璁板綍鍝簺妫€鏌ョ偣鎴愬姛杩囥€佸摢浜涙ā鍨嬫秷鑰楁洿浣庛€佸摢浜?Agent 鐘舵€佹洿鑱槑銆佺敤鎴峰鍝簺缁撴灉婊℃剰銆傜紪鎺掕€呭彲浠ユ牴鎹繖浜涘巻鍙插喅瀹氫笅娆¤澶嶇敤鍝釜鐘舵€併€侀伩寮€鍝釜澶辫触璺緞銆侀€夋嫨鍝釜妯″瀷銆?
## 6. 涓夊眰璋冨害缁撴瀯

### 瀹氫箟灞傦細DAG 涓氬姟娴佺▼

DAG 瀹氫箟浠诲姟鑺傜偣銆佷緷璧栧叧绯汇€佸苟琛屽垎鏀€佹眹鎬婚€昏緫銆佸け璐ョ瓥鐣ャ€佽祫婧愰渶姹傘€佹ā鍨嬪亸濂姐€佸伐鍏锋潈闄愬拰鎵ц鐜銆?
瀹冭В鍐崇殑鏄€滆繖浠朵簨搴旇鎬庢牱琚媶寮€鍋氣€濄€?
### 涓绘帶灞傦細Hub / Orchestrator

涓绘帶灞傝礋璐ｈ鍙?DAG锛屾壘鍒板綋鍓?ready 鐨勮妭鐐规壒娆★紝璋冨害 Worker 骞惰褰曠姸鎬併€傚畠瑕佸鐞嗕换鍔″鎵广€佸彇娑堛€侀噸璺戙€佹浛鎹€佹鏌ョ偣銆佷骇鐗┿€佸け璐ュ師鍥犲拰绛栫暐璇佹嵁銆?
瀹冭В鍐崇殑鏄€滅幇鍦ㄨ娲捐皝鍘诲仛锛屽嚭浜嗛棶棰樻€庝箞鍔炩€濄€?
### 鎵ц灞傦細Worker / Sandbox

鎵ц灞傛槸涓€鎵瑰彲浠ュ垱寤恒€佽皟搴︺€侀攢姣佺殑 Worker銆傛瘡涓?Worker 鎷垮埌 ExecutionSpec 鍚庯紝鍙墽琛屼竴涓竻妤氱殑鑺傜偣锛氱紪鐮併€佹祴璇曘€丷eview銆佺爺绌躲€佹眹鎬绘垨鏂囨。銆傚綋鍓嶅睍绀虹増涓昏璇佹槑鏈湴 worker path銆亀orktree isolation 鍜?opt-in sandbox gate锛涚敓浜х骇杩滅▼ worker fleet 浠嶅湪 roadmap銆?
Worker 涔嬮棿涓嶉潬鍏变韩鍐呭瓨鍗忎綔锛岃€屾槸閫氳繃 DAG 渚濊禆銆佹鏌ョ偣銆佷骇鐗╁拰鎶ュ憡浼犻€掔粨鏋溿€?
## 7. 杞欢鐮斿彂娴佺▼绀轰緥

杞欢鐮斿彂浠诲姟鍙互琚媶鎴愪竴鏉″苟琛?DAG锛?
```text
intake
  |
repo_scan
  |
plan
  |
task_split
  |
  +--> code_A --> review_A --> test_A --+
  +--> code_B --> review_B --> test_B --+--> integrate --> final_review --> summarize
  +--> code_C --> review_C --> test_C --+
```

姣忎釜缂栫爜鑺傜偣閮藉彲浠ヨ繍琛屽湪鐙珛 worktree 鎴?sandbox 涓€傚€欓€夋敼鍔ㄥ繀椤婚€氳繃楠岃瘉鍛戒护锛屾墠鍏佽 clean merge 鍥炴簮浠撳簱銆傞獙璇佸け璐ユ垨 merge conflict 涓嶄細姹℃煋涓诲伐浣滃尯銆?
杩欐潯娴佺▼鐨勪骇鍝佷环鍊兼槸锛氬涓紪鐮佹柟鍚戝彲浠ュ悓鏃舵帹杩涳紝Review 鍜屾祴璇曞彲浠ュ悆涓婃父鑺傜偣浜х墿锛屾渶鍚庣敱闆嗘垚鑺傜偣缁熶竴鏀跺彛銆?
## 8. Deep Research 娴佺▼绀轰緥

娣卞害璋冪爺浠诲姟鍙互琚媶鎴愬彟涓€鏉″苟琛?DAG锛?
```text
topic_split
  |
  +--> search_A --> digest_A --+
  +--> search_B --> digest_B --+--> synthesize --> report --> materials
  +--> search_C --> digest_C --+
```

澶氫釜鎼滅储鑺傜偣骞惰鏀堕泦璧勬枡锛屽涓暣鐞嗚妭鐐瑰苟琛屾彁鐐艰鐐癸紝鏈€缁堟眹鎬昏妭鐐圭敓鎴?Markdown 鎶ュ憡銆乻ource notes 鍜?material bundle銆傛瘡涓垎鏀彲浠ョ敤涓嶅悓妯″瀷銆佷笉鍚屽伐鍏枫€佷笉鍚?Session 鎭㈠鐐广€?
杩欐潯娴佺▼閫傚悎甯傚満璋冪爺銆佹妧鏈皟鐮斻€佽鏂囩患杩般€佺珵鍝佸垎鏋愬拰闀挎姤鍛婄敓鎴愩€?
## 9. 褰撳墠鍙睍绀鸿兘鍔?
褰撳墠鐗堟湰鏄湰鍦板彲杩愯鐨?swarm prototype锛屽凡缁忚兘灞曠ず杩欎簺鑳藉姏锛?
- Receptionist task hall锛氫换鍔″垪琛ㄣ€佷换鍔¤鎯呫€佸鎵广€佸彇娑堛€侀噸璺戙€佹浛鎹㈣妭鐐广€佺瓥鐣ユ浛鎹㈠缓璁€佺粨鏋滄憳瑕佸拰 Session 鎿嶄綔銆?- DAG 骞惰璋冨害锛歳eady batch 鍙互骞跺彂鎵ц锛岃妭鐐硅繍琛屻€佹鏌ョ偣銆佷骇鐗╁拰閿欒浼氳璁板綍銆?- 杞欢鐮斿彂闅旂锛歸orktree / branch isolation銆乿erification-gated clean merge銆侀獙璇佸け璐ュ拰鍐茬獊涓嶆薄鏌撴簮 repo銆?- Worker 鎵ц璺緞锛歅ool.Dispatch 鑳借 harness 鍦ㄩ殧绂?worktree 閲岃繍琛岋紝骞舵妸 WorktreeReport 鍐欏洖缁撴灉銆?- Deep Research 鍨傜洿 smoke锛氫笁璺?research branch銆乧heckpoint lineage銆乺eport 鍜?material artifact evidence銆?- Session 鎺у埗锛歠ork銆乺ollback銆乧lone-smartest锛屼互鍙婁换鍔＄骇鎵归噺 session 鎿嶄綔銆?- Token policy 灞€閮ㄥ涔狅細鍘嗗彶 checkpoint metrics 鍜岀敤鎴峰弽棣堝彲浠ュ奖鍝?model override锛宍semantic_review` 鍙互鎶戝埗鐩茬洰 recovery retry锛屾垚鍔?checkpoint 鍙湪灞€閮ㄨ矾寰勫鐢ㄣ€?- 宸ュ叿瀹夊叏锛歚read_file` / `write_file` 宸插崌绾т负 lexical + symlink/reparse-aware workspace confinement銆?- 鍗曟矙鐩?CubeSandbox MCP锛氬凡鏈夋湰鍦?VM/API 鐜涓嬬殑 opt-in 閫氳繃璁板綍锛岃鐩栧崟 sandbox 鍒涘缓銆乣/workspace` 鍑嗗銆乻andbox-local Python MCP stdio 鍚姩銆丮CP bridge 鍜屽悓姝?stop/destroy銆?- Worker launch 鐢熷懡鍛ㄦ湡鐘舵€侊細launch request 鍙互璁板綍 `launching`銆乣launched`銆乣failed`銆乣admitted`銆乣retired` 绛夌姸鎬侊紝鏀寔鎺у埗闈㈠璁★紝浣嗚繖杩樹笉鏄敓浜х骇杩滅▼ worker provisioning controller銆?
## 10. 褰撳墠涓嶈兘杩囧害澹版槑

灞曠ず鏃堕渶瑕佷繚鎸佽竟鐣屾竻妤氾細

- 涓嶈兘璇村畬鏁翠簯绔?managed agents 骞冲彴宸茬粡瀹屾垚銆?- 涓嶈兘璇村嚑鍗佷釜鐪熷疄瀹瑰櫒宸茬粡鑳芥樇澶滀笉鍋滃伐浣溿€?- 涓嶈兘璇?two-worker live CubeSandbox 骞跺彂宸茬粡璇佹槑锛岄櫎闈炴湁瀹屾暣 opt-in PASS transcript銆?- 涓嶈兘璇寸湡瀹?CubeSandbox cancellation/release 宸茶瘉鏄庯紝闄ら潪鏈夊畬鏁?opt-in PASS transcript銆?- 涓嶈兘璇?Docker/CubeSandbox provisioning controller 宸插畬鎴愶紱褰撳墠浠嶄笉鏄敓浜х骇杩滅▼ worker/container fleet銆?- 涓嶈兘璇村畬鏁?graph-wide token-efficiency engine 宸插畬鎴愶紱褰撳墠鏄眬閮?model override銆乫eedback銆乺etry 鎶戝埗鍜?checkpoint 澶嶇敤鍒囩墖銆?- 涓嶈兘鎶?fake harness 鐨勮蒋浠剁爺鍙戞垨 Deep Research smoke 璇存垚鐪熷疄鐢熶骇璐ㄩ噺璇佹槑銆?
涓€鍙ヨ瘽璁茶竟鐣岋細鐜板湪灞曠ず鐨勬槸鈥滆渹缇ゅ伐浣滃彴鐨勫彲杩愯鏋舵瀯鍒囩墖鈥濓紝涓嶆槸鈥滃凡缁忎笂绾跨殑浜戠鍏ㄨ嚜鍔ㄥ憳宸ュ洟闃熲€濄€?
## 11. 灞曠ず璺嚎

鎺ㄨ崘鐜板満鎸夎繖涓『搴忚锛?
1. 鐢ㄤ竴鍙ヨ瘽瀹氫綅璇存槑锛氭帴寰呭憳鎺ュ崟锛孋oordinator 鎸囨尌锛學orker 鍦ㄩ殧绂荤幆澧冩墽琛屻€?2. 璁插洓灞傝В鑰︼細Agent + 娌欑洅銆丆oordinator銆丼ession 璁板繂鏍戙€丼essionStore銆?3. 灞曠ず杞欢鐮斿彂 DAG锛氬苟琛岀紪鐮併€丷eview銆佹祴璇曘€亀orktree 闅旂銆侀獙璇侀棬绂併€乧lean merge銆?4. 灞曠ず Deep Research DAG锛氬苟琛屾悳绱€佸苟琛屾暣鐞嗐€佹眹鎬绘姤鍛婂拰鏉愭枡鍖呫€?5. 灞曠ず task hall锛氬鎵广€佸彇娑堛€侀噸璺戙€佹浛鎹€佹€荤粨銆丼ession 鎿嶄綔銆?6. 灞曠ず璇佹嵁鐭╅樀锛氬摢浜涜兘鍔涘凡鏈夋祴璇曪紝鍝簺 live smoke 浠嶆槸 opt-in gate銆?7. 鐢?roadmap 鏀跺熬锛氫粠鏈湴 prototype 璧板悜鐪熷疄 sandbox worker fleet 鍜屽畬鏁?token efficiency engine銆?
## 12. 浜у搧浠峰€兼€荤粨

Agent Hub 鐨勪环鍊间笉鏄涓€涓?Agent 鏇翠細鑱婂ぉ锛岃€屾槸璁?AI 宸ヤ綔浠庘€滃崟娆″璇濃€濆崌绾т负鈥滃彲缂栨帓鐨勪换鍔＄郴缁熲€濄€?
瀹冩妸鐢ㄦ埛鐩爣鍙樻垚宸ヤ綔璁㈠崟锛屾妸宸ヤ綔璁㈠崟鎷嗘垚 DAG锛屾妸 DAG 鑺傜偣浜ょ粰涓嶅悓瑙掕壊鍜屼笉鍚屾墽琛岀幆澧冿紝鎶婄粨鏋滄矇娣€杩?SessionStore锛屽啀璁╁巻鍙叉寚鏍囧拰鐢ㄦ埛鍙嶉鍙嶈繃鏉ュ奖鍝嶄笅涓€娆¤皟搴︺€?
鏈€缁堝舰鎬侀噷锛岀敤鎴峰彧闇€瑕佷竴涓帴寰呭憳鐞嗚В鑷繁鐨勬兂娉曘€傝儗鍚庣殑鏇村 Agent 鍜?Worker 鍙互寮傛鍗忎綔銆佹樇澶滄帹杩涖€侀殢鏃舵仮澶嶃€佹寔缁骇鍑猴紱褰撳墠灞曠ず鐗堝厛鎶婅繖濂楄渹缇ょ郴缁熺殑鍏抽敭杈圭晫鍋氭垚鍙繍琛屽垏鐗囥€?
杩欏氨鏄?Agent Hub锛氫竴涓湁鍓嶅彴銆佹湁鎸囨尌瀹樸€佹湁璁板繂鏍戙€佹湁鏃犵姸鎬佹矙鐩掑弻鎵嬬殑 Agent 铚傜兢宸ヤ綔鍙般€?