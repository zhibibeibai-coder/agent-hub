# Agent Hub Showcase Status

杩欓〉鏄睍绀哄墠鐘舵€佸揩鐓с€傚畠涓嶆浛浠?`REVIEW-BASELINE.md`锛屽彧鎶婂綋鍓嶅睍绀哄寘鑳借浠€涔堛€佸垰璺戣繃浠€涔堛€佷笉鑳借浠€涔堟斁鍦ㄤ竴璧枫€?
## 褰撳墠瀹氫綅

Agent Hub 褰撳墠鏄湰鍦板彲杩愯鐨?Agent 铚傜兢宸ヤ綔鍙?prototype锛?
- Receptionist 鎺ヤ綇鐢ㄦ埛鐩爣骞剁鐞?work order銆?- Coordinator / DAG 灞傛媶浠诲姟銆佹帓渚濊禆銆佸苟鍙戣皟搴︺€?- Agent 瀹氫箟韬唤銆乸rompt銆佸伐鍏枫€丮CP 鍜屾妧鑳姐€?- Session 淇濆瓨鍔ㄦ€佷换鍔′笂涓嬫枃锛孲essionStore 淇濆瓨 checkpoint銆乤rtifact銆佹寚鏍囧拰鍙嶉銆?- Worker 浣滀负鏃犵姸鎬佸弻鎵嬶紝鍦ㄦ湰鍦?worker path銆侀殧绂?worktree 鎴?opt-in sandbox gate 涓墽琛岃妭鐐广€?
## 灞曠ず鍏ュ彛

鍏堢湅锛?
```text
docs/AGENT-HUB-SHOWCASE-PACK.md
docs/AGENT-HUB-RECORDING-SCRIPT.md
docs/AGENT-HUB-EVIDENCE-MATRIX.md
```

鎺ㄨ崘妫€鏌ュ懡浠わ細

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-showcase.ps1
```

蹇€熷楠岋細

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-showcase.ps1 -SkipFull
```

## 鏈€杩戦獙璇?
鏈嚎绋嬪凡杩愯锛?
```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-showcase.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-showcase.ps1 -SkipFull
E:\go\bin\go.exe build -o agent-hub.exe ./cmd/hub/
.\agent-hub.exe --help
.\agent-hub.exe --sessions
```

缁撴灉锛?
- Full non-live showcase check锛歅ASS锛屽寘鍚?full default Go test銆乫ocused showcase tests 鍜?secret scan銆?- Quick non-live showcase check锛坄-SkipFull`锛夛細PASS锛岄€傚悎鐜板満蹇€熷楠屻€?- Local CLI build锛歅ASS锛岀敓鎴?`agent-hub.exe`锛沗--help` 鑳芥甯稿睍绀?CLI 鍏ュ彛锛宍--sessions` 鑳藉彧璇诲睍绀?session tree銆乻mart snapshot 鍜?agent head pointers銆?- Software task hall focused smoke锛歅ASS銆?- Deep Research focused smoke锛歅ASS銆?- Worktree isolation and verification gate锛歅ASS銆?- Token policy and feedback slice锛歅ASS銆?- Workspace tool confinement锛歅ASS锛屽叾涓?Windows 鏂囦欢 symlink 娴嬭瘯鍙兘 SKIP锛岀洰褰?symlink/junction 璇诲啓 escape 娴嬭瘯 PASS銆?- Secret scan锛歯o matches銆?- Live CubeSandbox opt-in smoke tests锛歯ot enabled銆?
## 鍙互璇?
- 鏈湴 swarm prototype 宸茬粡鑳藉睍绀?task hall銆亀ork order銆丏AG銆丼ession銆亀orktree isolation銆乼oken policy 灞€閮ㄥ涔犲拰 tool safety銆?- 杞欢鐮斿彂鍜?Deep Research 鏈?test-local 鍨傜洿 smoke锛屽彲浠ヨ瘉鏄?DAG 缁撴瀯銆佸苟鍙戝垎鏀€乧heckpoint lineage 鍜?artifact visibility銆?- Worktree flow 鏈夌湡瀹炰复鏃?git repo 娴嬭瘯锛岄獙璇?clean merge銆乿erification failure 鎷掔粷銆乵erge conflict 鎷掔粷鍜?source repo 涓嶆薄鏌撱€?- Token policy 宸叉湁灞€閮ㄩ棴鐜細鍘嗗彶 checkpoint metrics 鍜岀敤鎴峰弽棣堝奖鍝?model override锛宍semantic_review` 鍙姂鍒剁洸鐩?recovery retry銆?
## 涓嶈兘璇?
- 涓嶈兘璇村畬鏁翠簯绔?managed agents 骞冲彴宸茬粡瀹屾垚銆?- 涓嶈兘璇村嚑鍗佷釜鐪熷疄瀹瑰櫒宸茬粡鑳芥樇澶滀笉鍋滃伐浣溿€?- 涓嶈兘璇?fake harness 杞欢鐮斿彂鎴?Deep Research smoke 宸茶瘉鏄庣湡瀹炵敓浜ц川閲忋€?- 涓嶈兘璇村畬鏁?graph-wide token-efficiency engine 宸插畬鎴愩€?- 涓嶈兘璇?Docker/CubeSandbox provisioning controller 宸插畬鎴愩€?- 涓嶈兘璇?two-worker live CubeSandbox銆乴ive cancellation/release 鎴?live provisioning 宸茶瘉鏄庯紝闄ら潪鏈夊畬鏁?opt-in PASS transcript銆?
## Live CubeSandbox 鍙ｅ緞

榛樿灞曠ず妫€鏌ヤ笉浼氳缃换浣?`AGENT_HUB_RUN_CUBESANDBOX_*` 鐜鍙橀噺锛屼篃涓嶄細鍒涘缓 VM銆?
濡傛灉娌℃湁瀹屾暣 opt-in 杈撳嚭锛屽氨鍙锛?
```text
Repo has opt-in live CubeSandbox gates, but this showcase status does not prove live two-worker concurrency, live cancellation/release, or live provisioning.
```
