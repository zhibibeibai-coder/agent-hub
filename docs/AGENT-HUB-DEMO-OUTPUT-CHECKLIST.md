# Agent Hub Demo Output Checklist

杩欎唤娓呭崟缁欑幇鍦虹湅娴嬭瘯杈撳嚭鐢ㄣ€傚畠涓嶆柊澧炶瘉鎹紝鍙府浣犲垽鏂瘡鏉″懡浠よ窇鍑烘潵浠ュ悗搴旇鐪嬪摢鍑犺銆?
## 鍏ㄩ噺鍋ュ悍妫€鏌?
鍛戒护锛?
```powershell
E:\go\bin\go.exe test -count=1 ./...
```

鐪嬬偣锛?
- 姣忎釜鍖呮樉绀?`ok` 鎴?`[no test files]`銆?- 娌℃湁 `FAIL`銆?- 濡傛灉 Go cache 鍐欏叆绯荤粺鐩綍澶辫触锛屽厛璁剧疆 `GOCACHE` / `GOMODCACHE` 鍒颁粨搴撳唴鍐嶉噸璺戙€?
## 杞欢鐮斿彂 DAG

鍛戒护锛?
```powershell
E:\go\bin\go.exe test -count=1 ./cmd/hub -run "TestReceptionistApproveSoftwareWorkOrderRuns" -v
```

鐪嬬偣锛?
- `TestReceptionistApproveSoftwareWorkOrderRunsDAGWithWorktreeEvidence` PASS銆?- `TestReceptionistApproveSoftwareWorkOrderRunsFullSixteenNodeFlow` PASS銆?- `TestReceptionistApproveSoftwareWorkOrderRunsParallelCodingThenIntegration` PASS銆?- 杈撳嚭閲岃兘鐪嬪埌 `=== DAG: software-watch-feature ===`銆?- full flow 鑳界湅鍒?intake銆乺epo_scan銆乸lan銆乼ask_split銆佸苟琛?code/review/test銆乮ntegrate銆乫inal_review銆乻ummarize銆?
瑙ｉ噴鍙ｅ緞锛?
```text
杩欐槸杞欢鐮斿彂 DAG 鍜?worktree isolation 鐨勬灦鏋勭骇鍙繍琛岃瘉鎹紝涓嶆槸鐢熶骇绾х湡瀹?coding/review/test 璐ㄩ噺璇佹槑銆?```

## Deep Research DAG

鍛戒护锛?
```powershell
E:\go\bin\go.exe test -count=1 ./cmd/hub -run "DeepResearch" -v
```

鐪嬬偣锛?
- `TestReceptionistApproveDeepResearchProducesReportBundleAndBranchCheckpoints` PASS銆?- 杈撳嚭閲岃兘鐪嬪埌 `=== DAG: three-way-research ===`銆?- 鑳界湅鍒颁笁璺?research branch锛歚research_related_work`銆乣research_methodology`銆乣research_benchmarks`銆?- 鑳界湅鍒?`synthesize` 渚濊禆涓夎矾鍒嗘敮銆?
瑙ｉ噴鍙ｅ緞锛?
```text
杩欐槸 fake-harness research flow锛岃瘉鏄庡苟鍙戝垎鏀€乧heckpoint lineage 鍜?artifact visibility锛屼笉璇佹槑鐪熷疄 web/source retrieval 璐ㄩ噺銆?```

## Session 鎺у埗

鍛戒护锛?
```powershell
E:\go\bin\go.exe test -count=1 ./cmd/hub ./internal/session -run "Session|Smartest|Fork|Rollback|Clone" -v
```

鐪嬬偣锛?
- fork銆乺ollback銆乧lone-smartest 鐩稿叧娴嬭瘯 PASS銆?- task-level session controls 鐩稿叧娴嬭瘯 PASS銆?- `internal/session` 鐨勬寔涔呭寲銆佸弽棣堝拰 session tree 娴嬭瘯 PASS銆?
瑙ｉ噴鍙ｅ緞锛?
```text
褰撳墠璇佹槑鐨勬槸鏄惧紡 node/task session 鎿嶄綔锛屼笉鏄畬鏁磋嚜鍔?session tree orchestration銆?```

## Token policy

鍛戒护锛?
```powershell
E:\go\bin\go.exe test -count=1 ./internal/orchestrator ./internal/tokenpolicy ./internal/session -run "TokenPolicy|TokenFeedback|Policy" -v
```

鐪嬬偣锛?
- `TestDAGEngineTokenPolicyUsesHistoryToOverrideModel` PASS銆?- `TestDAGEngineTokenPolicyConsumesUserFeedback` PASS銆?- `TestDAGEngineTokenPolicySemanticReviewSkipsRecoveryRetry` PASS銆?- `internal/tokenpolicy` policy tests PASS銆?
瑙ｉ噴鍙ｅ緞锛?
```text
杩欐槸 model override銆乽ser feedback銆乻emantic_review 鍜岄儴鍒?checkpoint reuse 鐨勫眬閮ㄩ棴鐜紝涓嶆槸瀹屾暣 graph-wide token-efficiency engine銆?```

## Worktree isolation

鍛戒护锛?
```powershell
E:\go\bin\go.exe test -count=1 ./internal/gitops ./internal/worker -run "Worktree|AutoMerge|Verification" -v
```

鐪嬬偣锛?
- clean merge 娴嬭瘯 PASS銆?- verification failure 涓嶆薄鏌?source repo 娴嬭瘯 PASS銆?- empty verification commands fail closed 娴嬭瘯 PASS銆?- merge conflict abort 涓嶆薄鏌?source repo 娴嬭瘯 PASS銆?- worker path 鍦?isolated worktree 涓墽琛屽苟杩斿洖 `Result.Worktree` 鐨勬祴璇?PASS銆?
瑙ｉ噴鍙ｅ緞锛?
```text
璇佹槑鍊欓€夋敼鍔ㄦ潵鑷殧绂?worktree锛岄獙璇侀€氳繃鎵?clean merge锛屽け璐ュ拰鍐茬獊涓嶆薄鏌撴簮 repo銆?```

## Tool safety

鍛戒护锛?
```powershell
E:\go\bin\go.exe test -count=1 ./internal/tools -run "Symlink|Junction|Workspace|ReadFile|WriteFile" -v
```

鐪嬬偣锛?
- normal workspace read/write PASS銆?- symlink directory / junction escape 璇诲啓鎷掔粷娴嬭瘯 PASS銆?- Windows 闈炵鐞嗗憳鐜閲岋紝鏂囦欢 symlink 娴嬭瘯鍙兘 SKIP銆?
瑙ｉ噴鍙ｅ緞锛?
```text
褰撳墠瀹炶瘉瑕嗙洊鐩綍 symlink/junction escape锛涗笉瑕佽鎵€鏈?Windows reparse point 绫诲瀷閮藉凡璇佹槑銆?```

## Sandbox fake-runtime evidence

鍛戒护锛?
```powershell
E:\go\bin\go.exe test -count=1 ./internal/worker -run "Sandbox.*Parallel|DAGSiblings|Cancel.*Sandbox|SandboxWorkerCancel" -v
```

鐪嬬偣锛?
- fake runtime sandbox parallel tests PASS銆?- DAG sibling sandbox worker path tests PASS銆?- fake runtime cancellation release tests PASS銆?- live CubeSandbox opt-in tests鍦ㄦ病鏈夌幆澧冨彉閲忔椂 SKIP 鏄鏈熻涓恒€?
瑙ｉ噴鍙ｅ緞锛?
```text
fake runtime 璇佹槑浠ｇ爜璺緞鍜?release 璇箟锛涗笉鑳藉寘瑁呮垚鐪熷疄 CubeSandbox 鍙?worker 鎴栫湡瀹?CubeSandbox cancellation/release銆?```

## Secret scan

鍛戒护锛?
```powershell
rg -n "sk-ant-[A-Za-z0-9_-]{20,}|sk-[A-Za-z0-9_-]{20,}|tp-[A-Za-z0-9_-]{20,}|AKIA[0-9A-Z]{16}|-----BEGIN (RSA |OPENSSH |EC |DSA )?PRIVATE KEY-----" -S . -g "!**/.gomodcache/**" -g "!**/.gocache/**"
```

鐪嬬偣锛?
- 鏃犺緭鍑恒€?- `rg` 杩斿洖 exit 1 琛ㄧず鏈懡涓€?
## Live CubeSandbox opt-in

榛樿灞曠ず涓嶈璺戙€傚彧鏈夊畬鏁磋緭鍑哄悓鏃跺寘鍚?opt-in env銆佺湡瀹?`CUBE_API_URL`銆佺湡瀹?`CUBE_TEMPLATE_ID`銆佺洰鏍?`go test` 鍛戒护銆佹祴璇曠骇 `--- PASS` 鍜?package 绾?`PASS` / `ok`锛屾墠鑳芥妸瀵瑰簲 live smoke 璇存垚宸茶瘉鏄庛€?
娌℃湁瀹屾暣 transcript 鏃讹細

```text
repo has local VM opt-in PASS records; this live session did not rerun them.
```
