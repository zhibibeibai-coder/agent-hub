# Agent Hub One-Pager

## 涓€鍙ヨ瘽

Agent Hub 鏄竴涓?Agent 铚傜兢宸ヤ綔鍙帮細鐢ㄦ埛鍙潰瀵逛竴涓帴寰呭憳锛岃鍑虹洰鏍囧苟鎵瑰噯璁″垝锛涜儗鍚庣敱 Coordinator 鎷嗕换鍔°€佹帓 DAG銆佽皟搴︿笉鍚岃鑹茬殑 Agent锛屽啀鎶婃瘡涓妭鐐逛氦缁欐棤鐘舵€?Worker 鍦ㄩ殧绂荤幆澧冮噷鎵ц銆?
瀹冭瑙ｅ喅鐨勪笉鏄€淎I 鑳戒笉鑳藉洖绛旈棶棰樷€濓紝鑰屾槸鈥淎I 鑳戒笉鑳介暱鏈熸浛鎴戞帹杩涘伐浣溾€濄€?
## 涓轰粈涔堥渶瑕佸畠

鏅€氳亰澶?Agent 寰堥€傚悎鍥炵瓟闂锛屼絾闀夸换鍔′細鏆撮湶鍑犱釜闂锛?
- 涓婁笅鏂囪秺鏉ヨ秺闀匡紝浠诲姟鐘舵€佽秺鏉ヨ秺闅捐拷韪€?- 澶氳鑹插崗浣滃鏄撳彉鎴愰『搴忔壆婕旓紝鑰屼笉鏄湡姝ｅ苟琛屾帹杩涖€?- 澶辫触鍚庡緢闅剧煡閬撲粠鍝噷鎭㈠銆佽閲嶈瘯杩樻槸璇ユ崲绛栫暐銆?- 杞欢寮€鍙戙€佹祴璇曘€佺爺绌惰繖绫讳换鍔￠渶瑕侀殧绂绘墽琛岀幆澧冿紝涓嶈兘鎶婃墍鏈夋搷浣滃杩涘悓涓€涓繘绋嬨€?
Agent Hub 鐨勭瓟妗堟槸鎶娾€滄€濊€冣€濆拰鈥滄墽琛屸€濇媶寮€锛氬ぇ鑴戝彧璐熻矗瑙勫垝銆佸垎娲惧拰璁板繂锛屽弻鎵嬪彧璐熻矗鍦ㄥ彲閿€姣佺殑鐜閲屽共娲汇€?
## 鏍稿績鏋舵瀯

Agent Hub 鏈夊洓涓叧閿竟鐣岋細

- Receptionist 鏄墠鍙帮紝璐熻矗鐞嗚В鐢ㄦ埛鎰忓浘銆佸垱寤?work order銆佺瓑寰呯敤鎴锋壒鍑嗐€?- Coordinator 鏄笉骞叉椿鐨勬寚鎸ュ畼锛岃礋璐ｆ媶浠诲姟銆佹帓 DAG銆侀€夋嫨瑙掕壊鍜屾仮澶嶇偣銆?- Agent 鏄韩浠斤紝瀹氫箟 prompt銆佸伐鍏枫€丮CP銆佹妧鑳藉拰妯″瀷鍋忓ソ銆?- Session 鏄换鍔′笂涓嬫枃锛屼繚瀛樺璇濄€佽蹇嗐€佹鏌ョ偣鍜屼骇鐗╋紱鍚屼竴涓?Agent 鍙互鍚屾椂璺戝涓?Session銆?- Worker 鏄棤鐘舵€佸弻鎵嬶紝鎷垮埌 ExecutionSpec 鍚庢墽琛岃妭鐐癸紱褰撳墠鍙睍绀?worktree 闅旂銆乫ake sandbox 璇佹嵁鍜屽崟娌欑洅 opt-in smoke锛屽鍣ㄦ垨 VM worker fleet 鏄悗缁洰鏍囥€?- SessionStore 淇濆瓨鍘嗗彶鐘舵€侊紝璁╃郴缁熺煡閬撳摢涓?checkpoint 鏈€鑱槑銆佹渶鍊煎緱 fork銆乺ollback 鎴?clone銆?
杩欏杈圭晫瀵瑰簲 managed agents 鐨勫叚绫诲疄浣擄細`agents`銆乣environments`銆乣sessions`銆乣skills`銆乣memorystores`銆乣vaults`銆?
## 瀹冩€庝箞璺戜换鍔?
浠诲姟浼氳鎷嗘垚 DAG锛岃€屼笉鏄杩涗竴涓秴闀垮璇濄€?
杞欢鐮斿彂鍙互骞跺彂璺戝涓紪鐮佸垎鏀紝姣忎釜鍒嗘敮鍦ㄩ殧绂?worktree 涓骇鍑哄€欓€夋敼鍔紱review銆乼est 鍜?integration 鑺傜偣鍐嶆秷璐硅繖浜涗骇鐗╋紝鍙湁閫氳繃楠岃瘉鐨勫€欓€夋墠鍏佽 clean merge銆?
Deep Research 鍙互骞跺彂璺戝涓富棰樻悳绱㈠拰鏁寸悊鍒嗘敮锛屽垎鏀?checkpoint 姹囧叆 synthesize 鑺傜偣锛屾渶鍚庝骇鍑?Markdown report銆乻ource notes 鍜?material bundle銆?
姣忎釜鑺傜偣閮藉彲浠ユ湁鑷繁鐨勬ā鍨嬨€佸伐鍏枫€丼ession 鎭㈠鐐瑰拰鎵ц鐜銆傝繖鏍风郴缁熻兘鐢ㄤ究瀹滄ā鍨嬪仛绮楃瓫銆佸己妯″瀷鍋氱患鍚堝垽鏂紝涔熻兘璁?token policy 鏍规嵁鍘嗗彶琛ㄧ幇鍜岀敤鎴峰弽棣堝奖鍝嶄笅涓€娆¤皟搴︺€?
## 褰撳墠鑳藉睍绀轰粈涔?
褰撳墠椤圭洰宸茬粡鍏峰鏈湴鍙繍琛岀殑 swarm prototype 璇佹嵁锛?
- task hall 鏀寔浠诲姟鍒楄〃銆佸鎵广€佸彇娑堛€侀噸璺戙€佹浛鎹㈣妭鐐广€佹憳瑕佸拰 Session 鎿嶄綔銆?- DAG ready batch 鏈夊苟琛岃皟搴︼紝鑺傜偣杩愯銆乧heckpoint銆乤rtifact 鍜?error evidence 浼氳璁板綍銆?- 杞欢鐮斿彂 flow 鏈?worktree/branch isolation銆乿erification-gated clean merge銆佸啿绐佸拰楠岃瘉澶辫触涓嶆薄鏌撴簮 repo 鐨勬祴璇曡瘉鎹€?- Deep Research flow 鏈変笁璺?fake-harness research branch銆乧heckpoint lineage銆乺eport 鍜?material artifact evidence銆?- Token policy 宸茶兘娑堣垂鍘嗗彶 checkpoint metrics 鍜岀敤鎴峰弽棣堬紝褰卞搷 model override锛屽苟鐢?`semantic_review` 鎶戝埗鐩茬洰 recovery retry銆?- `read_file` / `write_file` 宸叉湁 symlink/reparse-aware workspace confinement銆?- 鍗曟矙鐩?CubeSandbox stdio MCP smoke 宸叉湁鏈湴 VM/API 閫氳繃璁板綍銆?
## 褰撳墠涓嶈兘杩囧害澹版槑

杩欎笉鏄畬鏁翠簯绔?managed agents 骞冲彴銆?
杩樹笉鑳借鍑犲崄涓湡瀹炲鍣ㄥ凡缁忚兘鏄煎涓嶅仠宸ヤ綔锛泃wo-worker live CubeSandbox銆佺湡瀹?cancellation/release 鍜?live provisioning 褰撳墠鍙湁 opt-in gate锛屾病鏈夊畬鏁?PASS transcript 鏃朵笉鑳借宸茶瘉鏄庯紱鍗充娇鏈潵鎷垮埌 PASS transcript锛屼篃涓嶈兘鎵╁ぇ鎴愮敓浜х骇瀹瑰櫒闆嗙兢锛涗笉鑳借 Docker/CubeSandbox provisioning controller 宸插畬鎴愶紱涔熶笉鑳借瀹屾暣 graph-wide token-efficiency engine 宸插畬鎴愩€?
鏇村噯纭殑璇存硶鏄細Agent Hub 宸茬粡鎶婅渹缇ゅ伐浣滃彴鐨勫叧閿竟鐣岀珛璧锋潵浜嗐€傚畠鑳藉睍绀衡€滄帴寰呭憳鎺ュ崟銆丆oordinator 鎸囨尌銆丄gent 瀹氫箟韬唤銆丼ession 淇濆瓨浠诲姟銆乄orker 浣滀负鏃犵姸鎬佸弻鎵嬫墽琛屻€佷骇鐗╁拰璇佹嵁鍥炲埌 task hall鈥濈殑鏈湴鍙繍琛屽垏鐗囥€?
## 灞曠ず鏀跺熬

Agent Hub 鐨勬柟鍚戜笉鏄仛涓€涓洿浼氳亰澶╃殑 Agent锛岃€屾槸鍋氫竴濂楄兘鎺ュ崟銆佽兘鍒嗗伐銆佽兘鐣欒瘉鎹€佽兘鎭㈠銆佽兘骞惰鎺ㄨ繘鐨?Agent 铚傜兢绯荤粺銆?