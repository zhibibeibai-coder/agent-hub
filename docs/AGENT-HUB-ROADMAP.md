# Agent Hub 铚傜兢宸ヤ綔鍙拌矾绾垮浘涓庨獙鏀跺湴鍥?
## 鐩殑

杩欎唤鏂囨。鎶?Agent Hub 鐨勪骇鍝佹効鏅媶鎴愬伐绋嬮獙鏀跺彛銆傚畠涓嶆浛浠?`REVIEW-BASELINE.md`锛屼篃涓嶆妸鎰挎櫙鍐欐垚宸插畬鎴愪簨瀹烇紱瀹冨彧鍥炵瓟涓€涓棶棰橈細鎬庢牱涓€姝ユ鎶娾€滀竴澹颁护涓嬨€佽渹缇ゆ樇澶滃伐浣溾€濈殑绯荤粺鍋氱湡銆?
## 鏈€缁堝舰鎬?
Agent Hub 鐨勭洰鏍囧舰鎬佹槸锛?
- 鐢ㄦ埛鍙潰瀵逛竴涓?Receptionist銆?- Receptionist 鎶婅嚜鐒惰瑷€鍙樻垚 work order銆?- Coordinator 鍙礋璐ｆ媶浠诲姟銆佹帓 DAG銆佹淳瑙掕壊銆侀€?Session锛屼笉鐩存帴骞叉椿銆?- Agent 鍙畾涔夎韩浠姐€乸rompt銆佸伐鍏枫€丮CP銆佹妧鑳藉拰妯″瀷鍋忓ソ銆?- Session 鎵胯浇鍔ㄦ€佷换鍔′笂涓嬫枃锛屽悓涓€涓?Agent 鍙互鍚屾椂璺戝涓?Session銆?- Worker 鏄棤鐘舵€佸弻鎵嬶紝杩愯鍦ㄧ嫭绔嬫矙鐩掋€佸鍣ㄦ垨 VM 涓€?- SessionStore 淇濆瓨 Session銆佹鏌ョ偣銆佷骇鐗┿€佽蹇嗐€佺敤鎴峰弽棣堝拰绛栫暐鎸囨爣銆?- Token policy 浠庡巻鍙茶〃鐜般€佺敤鎴峰弽棣堝拰纭寚鏍囦腑瀛︿範锛屽奖鍝嶆ā鍨嬨€佹鏌ョ偣銆侀噸璇曞拰鏇挎崲绛栫暐銆?- 杞欢鐮斿彂鍜?Deep Research 閮借兘浠?DAG 鏂瑰紡骞惰鎵ц锛屽苟鎶婄粨鏋滃甫鍥炰换鍔″ぇ鍘呫€?
## 楠屾敹鍘熷垯

姣忎釜閲岀▼纰戦兘蹇呴』鏈夎涓鸿瘉鎹€備互涓嬪唴瀹逛笉鑳藉崟鐙畻瀹屾垚锛?
- 鍙湁 YAML 妯℃澘锛屾病鏈夋墽琛岃矾寰勩€?- 鍙湁绫诲瀷瀛楁锛屾病鏈夎 worker銆乺unner 鎴?DAG 娑堣垂銆?- 鍙湁 fake harness锛屽嵈澹扮О鐪熷疄浜у搧璐ㄩ噺銆?- 鍙湁 skipped smoke test锛屽嵈澹扮О live CubeSandbox 閫氳繃銆?- 鍙湁 worker registry銆乺oster 鎴?launch request锛屽嵈澹扮О provisioning controller 瀹屾垚銆?- 鍙湁 token logging 鎴?CostGuard锛屽嵈澹扮О token-efficiency engine 瀹屾垚銆?
## P0锛氬墠鍙板拰宸ヤ綔璁㈠崟

鐩爣鏄鐢ㄦ埛涓嶉渶瑕佽鍛戒护锛屽彧鍜屼竴涓帴寰呭憳璇磋瘽銆?
宸插叿澶囩殑璇佹嵁锛?
- task hall 宸叉湁浠诲姟鍒楄〃銆佽鎯呫€佸鎵广€佸彇娑堛€侀噸璺戙€佹浛鎹€佹憳瑕併€?- work order 鍙互璁板綍鐘舵€併€乼imeline銆乧heckpoint銆乤rtifact 鍜?node run evidence銆?- supervised daemon 鍙互澶勭悊瀹夊叏 queued/stale work order銆?
涓嬩竴姝ラ獙鏀跺彛锛?
- 鑷劧璇█ follow-up 鑳界ǔ瀹氱粦瀹氭纭换鍔★紝鑰屼笉鏄彧闈犺鍒欏懡浠ゃ€?- 鍓嶅彴鑳借В閲娾€滀负浠€涔堝仠浜嗏€濃€滀笅涓€姝ヨ绛変粈涔堚€濃€滃摢涓妭鐐归渶瑕佺敤鎴峰喅绛栤€濄€?- 澶氫釜 work order 骞惰鏃讹紝foreground task 浼樺厛绾у拰鍚庡彴浠诲姟鎽樿閮藉彲瑙併€?
## P1锛欳oordinator 鐪熸鍙綋鎸囨尌瀹?
鐩爣鏄 Coordinator 涓嶅共娲伙紝鍙仛浠诲姟鎷嗚В鍜岃皟搴﹀喅绛栥€?
宸插叿澶囩殑璇佹嵁锛?
- DAGEngine 鑳借繍琛?ready batch锛屽苟鎶婅妭鐐规淳缁?Pool銆?- NodeRunRecord銆乧heckpoint銆乤rtifact 鍜?recovery evidence 鍙互鍥炴祦銆?- Token policy 鐨勫眬閮ㄥ喅绛栧凡鑳借繘鍏?execution spec 鍜?recovery 璺緞銆?
涓嬩竴姝ラ獙鏀跺彛锛?
- Coordinator 鐢熸垚鎴栭€夋嫨 DAG 鏃讹紝鑳芥樉寮忕粦瀹?role銆乵odel銆乻kills銆丮CP銆乻ession checkpoint 鍜?sandbox policy銆?- 鏇挎崲鑺傜偣涓嶅彧鏄?pending intent锛岃鑳藉舰鎴愬彈鎺?DAG surgery 鎴栨槑纭殑 rerun branch 璁″垝銆?- recovery銆乺eplacement銆乧heckpoint reuse 閮借鏈夌粺涓€绛栫暐瑙ｉ噴锛岃€屼笉鏄垎鏁ｅ湪澶氫釜灞€閮?seam銆?
## P2锛欰gent 鑺卞悕鍐屽拰鑳藉姏鍖?
鐩爣鏄渶澶氱害 20 涓?Agent 瑙掕壊锛屽悇鑷湁鐙珛 prompt銆佸伐鍏枫€丮CP 鍜屾妧鑳介泦銆?
宸插叿澶囩殑璇佹嵁锛?
- role銆乻kills銆丮CP refs銆乼ools 鍜?backend policy 宸茬粡鑳借繘鍏?worker 鎵ц鍚堝悓銆?- required skill / required MCP 鏈?fail-closed 璇箟銆?- sandbox MCP process-launch seam 鍜屽崟娌欑洅 stdio MCP smoke 宸叉湁璇佹嵁銆?
涓嬩竴姝ラ獙鏀跺彛锛?
- 瀹氫箟涓€浠戒骇鍝佺骇 roster锛岃鐩栦骇鍝併€佹灦鏋勩€佺紪鐮併€丷eview銆佹祴璇曘€佹枃妗ｃ€佺爺绌躲€侀泦鎴愮瓑瑙掕壊銆?- 姣忎釜瑙掕壊鐨勫伐鍏峰拰 MCP 鏉冮檺瑕佸彲瀹¤锛屼笉鑳界敱 Worker 鑷繁闅忔剰鎵╂潈銆?- 鑳借瘉鏄庡悓涓€ DAG 涓笉鍚岃妭鐐瑰姞杞戒簡涓嶅悓 role package锛屽苟涓斿伐鍏锋潈闄愪笉鍚屻€?
## P3锛氭棤鐘舵€佹矙鐩?Worker 闆嗙兢

鐩爣鏄 Worker 鎴愪负鍙攢姣佸弻鎵嬶紝鑰屼笉鏄甫闀挎湡璁板繂鐨?Agent 鏈綋銆?
宸插叿澶囩殑璇佹嵁锛?
- fake runtime 宸茶瘉鏄庝袱涓?required SandboxWorker 鍙互骞跺彂 acquire銆佹墽琛屻€乺elease銆?- runner-to-fake-sandbox cancellation release 宸茶瘉鏄庛€?- 鍗曟矙鐩?CubeSandbox stdio MCP smoke 宸查€氳繃銆?- live two-worker CubeSandbox smoke 鏈?opt-in gate锛屼絾褰撳墠灞曠ず鍖呮病鏈夊畬鏁?PASS transcript锛屼笉鑳藉绉扮湡瀹炲弻 Worker 骞跺彂宸茶瘉鏄庛€?- live CubeSandbox cancellation/release smoke 鏈?opt-in gate锛屼絾褰撳墠灞曠ず鍖呮病鏈夊畬鏁?PASS transcript锛屼笉鑳藉绉扮湡瀹炲彇娑堝悗 release/destroy 宸茶瘉鏄庛€?- CubeSandbox launch provisioning smoke 鏈?opt-in gate锛屼絾褰撳墠灞曠ず鍖呮病鏈夊畬鏁?PASS transcript锛屼笉鑳藉绉扮湡瀹?create/destroy-gated registry admission 宸茶瘉鏄庛€?
涓嬩竴姝ラ獙鏀跺彛锛?
- Docker/CubeSandbox provisioning controller 鑳芥寜闇€姹傚垱寤恒€佹敞鍐屻€佸仴搴锋鏌ャ€侀€€浼戝拰閿€姣佺湡瀹?Worker銆?- 鎶婂綋鍓?create/destroy-gated registry admission 鎺ㄨ繘涓洪暱鏈熻繙绋?worker/container 杩涚▼鐨勫垱寤恒€佸仴搴锋鏌ャ€侀€€浼戝拰鍒嗗竷寮忓彂鐜般€?- 澶辫触璺緞瑕佽褰?created/destroyed/active stats锛岄伩鍏?VM 娉勬紡璇佹嵁缂哄け銆?
## P4锛歋ession 璁板繂鏍戝拰 SessionStore

鐩爣鏄 Agent 鍙鍒躲€佸彲鍥炴粴銆佸彲浠庢渶鑱槑鐘舵€佹仮澶嶃€?
宸插叿澶囩殑璇佹嵁锛?
- node-level 鍜?task-level fork銆乺ollback銆乧lone-smartest 宸叉湁娴嬭瘯銆?- local SessionStoreBackend銆乄orkspaceSnapshotBackend銆丄rtifactStoreBackend銆丯odeRunLedger seam 宸插瓨鍦ㄣ€?- checkpoint duration銆乼oken metrics銆佺敤鎴峰弽棣堝凡缁忓彲浠ヨ繘鍏ュ悗缁瓥鐣ュ巻鍙层€?
涓嬩竴姝ラ獙鏀跺彛锛?
- smartest checkpoint 涓嶅彧鎸?token锛岃缁煎悎鎴愬姛鐜囥€佺敤鎴峰弽棣堛€乨uration銆佷骇鐗╄川閲忓拰瑙掕壊绫诲瀷銆?- SessionStore 闇€瑕佷簯绔垨杩滅▼ adapter锛岃€屼笉鏄彧鍋滅暀鍦ㄦ湰鍦?JSON銆?- Worker 閲嶅缓鏃跺繀椤昏兘浠庢寚瀹?Session checkpoint 鎭㈠锛屽苟璇佹槑鎭㈠鍚庣殑涓婁笅鏂囧奖鍝嶆墽琛岀粨鏋溿€?
## P5锛歍oken efficiency 绛栫暐灞?
鐩爣鏄绯荤粺浠庡巻鍙蹭腑瀛︿範锛岃€屼笉鏄瘡娆′粠闆跺紑濮嬬寽妯″瀷鍜岀瓥鐣ャ€?
宸插叿澶囩殑璇佹嵁锛?
- 鍘嗗彶 checkpoint metrics 鍙互褰卞搷 ModelOverride銆?- persisted user feedback 鍙互褰卞搷妯″瀷閫夋嫨銆?- `semantic_review` 鍙互鎶戝埗鑷姩 recovery retry銆?- 鎴愬姛瑙掕壊 checkpoint 宸叉湁灞€閮ㄥ鐢ㄨ瘉鎹€?
涓嬩竴姝ラ獙鏀跺彛锛?
- replacement preference 涓嶈兘鍙仠鐣欏湪寤鸿锛岃鑳借繘鍏ュ彈鎺ф墽琛岃矾寰勬垨鏄庣‘鎷掔粷璺緞銆?- checkpoint reuse policy 瑕佽鐩栧浘绾т緷璧栵紝鑰屼笉鏄彧澶勭悊灞€閮ㄦ棤渚濊禆鍦烘櫙銆?- duration銆佹垚鏈€佹垚鍔熺巼銆佺敤鎴峰弽棣堣褰㈡垚缁熶竴璇勫垎锛屼笉鍐嶆槸鍒嗘暎鍚彂寮忋€?- 姣忔绛栫暐鍐崇瓥閮借鑳藉湪 task summary 涓В閲娾€滀负浠€涔堥€夎繖涓ā鍨嬫垨 checkpoint鈥濄€?
## P6锛氳蒋浠剁爺鍙戜骇鍝佹祦

鐩爣鏄杞欢鐮斿彂 DAG 浜у嚭鐪熷疄鍙氦浠樻敼鍔ㄣ€?
宸插叿澶囩殑璇佹嵁锛?
- worktree/branch isolation銆乿erification gate銆乧lean merge銆乧onflict rejection 宸叉湁鐪熷疄 git repo 娴嬭瘯銆?- task-hall `/approve -> dag:software-watch` 宸叉湁娴嬭瘯绾у瀭鐩?smoke銆?- 16-node fake-harness software flow 宸茶瘉鏄庡苟琛岀紪鐮併€乺eview/test/integration 鐨?DAG 缁撴瀯銆?
涓嬩竴姝ラ獙鏀跺彛锛?
- 鐢ㄧ湡瀹?coding/review/test harness 璺戝畬鏁磋蒋浠剁爺鍙?demo锛岃€屼笉鏄彧鐢?fake harness銆?- 澶氫釜 coding Worker 骞跺彂浜у嚭鍊欓€夊垎鏀紝review/test gate 鐪熷疄妫€鏌ヨ川閲忋€?- 闆嗘垚鑺傜偣澶勭悊澶氫釜鍊欓€夊垎鏀紝骞跺湪澶辫触鏃朵繚鐣欏彲瑙ｉ噴鐨勫洖婊氬拰鏇挎崲璺緞銆?
## P7锛欴eep Research 浜у搧娴?
鐩爣鏄 Deep Research DAG 浜у嚭鐪熷疄鎶ュ憡銆佹潵婧愮瑪璁板拰鏉愭枡鍖呫€?
宸插叿澶囩殑璇佹嵁锛?
- test-local `/approve -> dag:three-way-research` 宸茶瘉鏄庡垎鏀苟鍙戙€乧heckpoint lineage銆乤rtifact discovery 鍜?task hall visibility銆?
涓嬩竴姝ラ獙鏀跺彛锛?
- 鎺ュ叆鐪熷疄 web/source retrieval锛岃€屼笉鏄彧鐢?fake harness 浜х墿銆?- 姣忎釜鐮旂┒鍒嗘敮浜у嚭 source notes銆乵aterial bundle 鍜屽彲杩芥函 citation銆?- synthesize 鑺傜偣鑳借В閲婃潗鏂欏彇鑸嶏紝骞惰緭鍑?Markdown 鎶ュ憡鎴?PPT/brief 浜や粯鐗┿€?
## P8锛歮anaged agents 鍏ā鍧椾骇鍝佸寲

鐩爣鏄妸 agents銆乪nvironments銆乻essions銆乻kills銆乵emorystores銆乿aults 浠庢蹇靛彉鎴愬彲閰嶇疆瀹炰綋銆?
楠屾敹鍙ｏ細

- `agents`锛氳鑹?roster 鍙厤缃€佸彲瀹¤銆佸彲鐗堟湰鍖栥€?- `environments`锛歴andbox/container/VM policy 鍙厤缃紝骞惰 worker 鎵ц璺緞娑堣垂銆?- `sessions`锛氬悓涓€ Agent 澶?Session 骞惰鍙瀵熴€佸彲 fork銆佸彲 rollback銆?- `skills`锛氭妧鑳藉寘鍙互鎸傝浇鍒拌鑹诧紝required skill 缂哄け浼?fail closed銆?- `memorystores`锛氳蹇嗕綔涓?Session 鎴栦换鍔¤祫婧愭寕杞斤紝涓嶇粦瀹?Worker 鏈湴鐘舵€併€?- `vaults`锛氬嚟鎹€氳繃鍙楁帶杈圭晫娉ㄥ叆锛屼换鍔℃憳瑕佸拰鏃ュ織涓嶅緱娉勯湶瀵嗛挜銆?
## 杩戞湡浼樺厛椤哄簭

1. 淇 policy replacement 鎺ュ彈鐨勫箓绛夋€э紝閬垮厤鍚屼竴 suggestion 琚噸澶嶆帴鍙楁垚澶氫釜 pending rerun銆?2. 鍋?Docker/CubeSandbox provisioning controller 鐨勭涓€鏉＄湡瀹炲垱寤恒€佹敞鍐屻€侀€€浼戦棴鐜€?3. 鎶?replacement preference 鍜?checkpoint policy 浠庡缓璁帹杩涘埌鍙楁帶鎵ц璺緞銆?4. 鍋氫竴鏉＄湡瀹?harness 鐨勮蒋浠剁爺鍙?demo锛岃瘉鏄庝笉鏄?fake flow銆?5. 鍋氫竴鏉＄湡瀹?retrieval 鐨?Deep Research demo锛岃瘉鏄庝笉鏄?fixture report銆?
## 鎴愬姛鏍囧噯

杩欏绯荤粺绗竴娆″彲浠ョО涓衡€滆渹缇ゅ伐浣滃彴鈥濇椂锛岃嚦灏戣鍚屾椂婊¤冻锛?
- 鐢ㄦ埛鍙€氳繃 Receptionist 鍒涘缓鍜岀鐞嗕换鍔°€?- Coordinator 鑳芥妸鐩爣鎷嗘垚 DAG锛屽苟璋冨害澶氫釜瑙掕壊骞惰宸ヤ綔銆?- 鑷冲皯涓や釜鐪熷疄闅旂 Worker 鑳藉湪鍚屼竴涓?DAG batch 涓苟鍙戞墽琛屻€?- 姣忎釜 Worker 閮藉彲閿€姣侊紝浠诲姟涓婁笅鏂囨潵鑷?SessionStore锛岃€屼笉鏄潵鑷?Worker 鏈湴璁板繂銆?- 杞欢鐮斿彂浠诲姟鑳藉湪闅旂鍒嗘敮閲屼骇鍑恒€侀獙璇併€佸悎骞跺€欓€夋敼鍔ㄣ€?- Deep Research 浠诲姟鑳藉苟琛屾绱€佹暣鐞嗐€佹眹鎬诲苟浜や粯鍙拷婧姤鍛娿€?- Token policy 鑳戒粠鍘嗗彶銆佸弽棣堝拰鎸囨爣涓奖鍝嶆ā鍨嬨€乧heckpoint銆乺etry 鍜?replacement銆?- task hall 鑳借В閲婂綋鍓嶇姸鎬併€佸け璐ュ師鍥犮€佷笅涓€姝ュ拰闇€瑕佺敤鎴峰喅绛栫殑鐐广€?