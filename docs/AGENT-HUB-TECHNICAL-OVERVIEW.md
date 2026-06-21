锘? Agent Hub Technical Overview

> This file keeps the longer engineering overview that used to live in README. For the showcase entry, start with `docs/AGENT-HUB-SHOWCASE-PACK.md`.

## 鏋舵瀯鍏ㄦ櫙

```
鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?
鈹?                      鐢ㄦ埛灞?                                 鈹?
鈹?    agent-hub "鐮旂┒涓婚" | --pipeline | --watch | --sessions  鈹?
鈹溾攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?
鈹?                  缂栨帓灞?(Orchestrator)                        鈹?
鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?鈹?
鈹? 鈹?Coordinator (澶ц剳)  鈹? 鈹?DAG Engine (璋冨害寮曟搸)           鈹?鈹?
鈹? 鈹?鈹€ 鐩爣鎷嗚В          鈹? 鈹?鈹€ 鎷撴墤鎺掑簭骞惰璋冨害              鈹?鈹?
鈹? 鈹?鈹€ Agent 鑺卞悕鍐?     鈹? 鈹?鈹€ 渚濊禆瑙ｆ瀽 + 缁撴灉娉ㄥ叆           鈹?鈹?
鈹? 鈹?鈹€ SelfReview 鍐崇瓥   鈹? 鈹?鈹€ 鑷姩鎭㈠ (Session Fork)      鈹?鈹?
鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?鈹?
鈹?                             鈹?                               鈹?
鈹?             鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹尖攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?              鈹?
鈹?             鈻?              鈻?              鈻?              鈹?
鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?      鈹?
鈹? 鈹?           Worker Pool + LoadBalancer             鈹?      鈹?
鈹? 鈹?   (least_in_flight / round_robin / consistent)   鈹?      鈹?
鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?      鈹?
鈹?            鈹?         鈹?         鈹?                         鈹?
鈹溾攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹尖攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹尖攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹尖攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?
鈹?            鈻?         鈻?         鈻?                         鈹?
鈹?       鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?              鈹?
鈹?       鈹?      涓棿浠舵磱钁遍摼                   鈹?              鈹?
鈹?       鈹? Logging 鈫?Timeout 鈫?Retry 鈫?CostGuard            鈹?
鈹?       鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?              鈹?
鈹溾攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?
鈹?                    妯″瀷璺敱灞?                               鈹?
鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?  鈹?
鈹? 鈹?MiMo     鈹? 鈹侱eepSeek  鈹? 鈹?Claude   鈹? 鈹侽penAI/GPT鈹?  鈹?
鈹? 鈹?涓荤伀鍔?   鈹? 鈹?澶囩敤     鈹? 鈹?璐ㄩ噺閿?  鈹? 鈹?璐ㄩ噺閿?  鈹?  鈹?
鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?  鈹?
鈹溾攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?
鈹?                  Harness 鎵ц鍐呮牳灞?                          鈹?
鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹?
鈹? 鈹? CoderHarness (tool loop)   鈹? ReviewHarness         鈹? 鈹?
鈹? 鈹? read_file 鈫?write_file     鈹? LLM 璐ㄩ噺璇勫          鈹? 鈹?
鈹? 鈹? 鈫?git_diff 鈫?final         鈹?                       鈹? 鈹?
鈹? 鈹溾攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹尖攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹?
鈹? 鈹?TestHarness (build+vet+test)鈹? ResearchHarness       鈹? 鈹?
鈹? 鈹?                            鈹? LLM 娣卞害鐮旂┒          鈹? 鈹?
鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹?
鈹溾攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?
鈹?                     Tool 绯荤粺 (v1)                           鈹?
鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?                鈹?
鈹? 鈹俽ead_file 鈹? 鈹倃rite_file鈹? 鈹?git_diff 鈹?                鈹?
鈹? 鈹?workspace鈹? 鈹?workspace鈹? 鈹? 鍙    鈹?                鈹?
鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?                鈹?
鈹? 鏉冮檺鍒ゅ畾: Capabilities 鈭?AgentSpec.Tools 鈫?鏈€缁堝伐鍏烽泦      鈹?
鈹溾攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?
鈹?                    璁板繂灞?                                   鈹?
鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹愨攤
鈹? 鈹?SessionStore (鏍?   鈹? 鈹?MemoryStore (鎸佷箙)               鈹傗攤
鈹? 鈹?Fork/Rollback/Clone 鈹? 鈹?JSON 钀界洏 + 鑷姩瀛樻。              鈹傗攤
鈹? 鈹?Snapshot/Smart 鏍囪 鈹? 鈹?SHA256 鏍￠獙 + 鐗堟湰绠＄悊            鈹傗攤
鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹樷攤
鈹溾攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?
鈹?                  鍩虹璁炬柦灞?                                  鈹?
鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹屸攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?鈹?
鈹? 鈹?Sandbox 璺緞  鈹? 鈹?Pipewatch                            鈹?鈹?
鈹? 鈹?opt-in gates  鈹? 鈹?鏂囦欢鐩戝惉 鈫?Pipeline 鑷姩瑙﹀彂          鈹?鈹?
鈹? 鈹?evidence-gated鈹? 鈹?                                     鈹?鈹?
鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹? 鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?鈹?
鈹斺攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹?
```

## 鐩綍缁撴瀯锛堟憳瑕侊級

```
agent-hub/
鈹溾攢鈹€ cmd/hub/
鈹?  鈹溾攢鈹€ main.go             # 鍏ュ彛锛欳LI 瑙ｆ瀽銆佺粍浠惰閰嶃€佽緭鍑?
鈹?  鈹溾攢鈹€ watch_cmd.go        # --watch 妯″紡 CLI
鈹?  鈹溾攢鈹€ output.go           # 杈撳嚭鏍煎紡鍖栵紙鎶ヨ〃/鎽樿/JSON瀵煎嚭锛?
鈹?  鈹斺攢鈹€ handlers.go         # --sessions / --fork CLI 澶勭悊鍣?

鈹溾攢鈹€ internal/
鈹?  鈹溾攢鈹€ types/types.go      # Task/DAG/AgentSpec/Endpoint/Message 鏍稿績绫诲瀷

鈹?  鈹溾攢鈹€ orchestrator/
鈹?  鈹?  鈹溾攢鈹€ orchestrator.go # Worker/Coordinator/Orchestrator 鎺ュ彛
鈹?  鈹?  鈹溾攢鈹€ dag_engine.go   # DAG 鎷撴墤鎺掑簭骞惰寮曟搸
鈹?  鈹?  鈹溾攢鈹€ hub.go          # Hub 缂栨帓鍣紙Run/RunDAG/Session闆嗘垚锛?
鈹?  鈹?  鈹斺攢鈹€ recovery.go     # tryRecover/snapshotSuccess 鑷姩鎭㈠

鈹?  鈹溾攢鈹€ llm/
鈹?  鈹?  鈹溾攢鈹€ client.go       # Client 缁撴瀯浣?+ NewClient + Stats
鈹?  鈹?  鈹溾攢鈹€ router.go       # 璺敱閫昏緫锛圥rimary/Quality 璺敱闄嶇骇閾撅級
鈹?  鈹?  鈹斺攢鈹€ transport.go    # HTTP 浼犺緭 + SSE 瑙ｆ瀽 + 妯″瀷绾х啍鏂?

鈹?  鈹溾攢鈹€ worker/
鈹?  鈹?  鈹溾攢鈹€ goroutine.go    # GoroutineWorker锛坔arness/legacy 鍙岃矾寰勶級
鈹?  鈹?  鈹溾攢鈹€ sandbox.go      # SandboxWorker锛圕ubeSandbox 妯″紡锛?
鈹?  鈹?  鈹溾攢鈹€ sandbox_factory.go  # SandboxFactory锛堟俯姹?+ 鎸夐渶鍒涘缓/閿€姣侊級
鈹?  鈹?  鈹溾攢鈹€ sandbox_handle.go   # SandboxHandle锛堟矙绠卞彞鏌?+ 鍛戒护鎵ц锛?
鈹?  鈹?  鈹溾攢鈹€ sandbox_config.go   # SandboxConfig 绫诲瀷瀹氫箟
鈹?  鈹?  鈹溾攢鈹€ pool.go         # Pool 璋冨害鍣紙Dispatch + 宸ュ叿娉ㄥ叆锛?
鈹?  鈹?  鈹溾攢鈹€ loadbalancer.go # 5 绉嶈礋杞藉潎琛″疄鐜?
鈹?  鈹?  鈹溾攢鈹€ registry.go     # Registry锛圵orker 绫诲瀷閫夋嫨 + Harness 瑙ｆ瀽锛?
鈹?  鈹?  鈹溾攢鈹€ registry_test.go # Capability 杩囨护娴嬭瘯
鈹?  鈹?  鈹斺攢鈹€ hub_wiring.go   # WireHubAndPool锛堢粺涓€瑁呴厤鍏ュ彛锛?

鈹?  鈹溾攢鈹€ coordinator/
鈹?  鈹?  鈹溾攢鈹€ coordinator.go  # DefaultCoordinator: LLM 鐩爣鎷嗚В
鈹?  鈹?  鈹溾攢鈹€ self_review.go  # SelfReview: CONTINUE/FORK/ROLLBACK/CLONE
鈹?  鈹?  鈹溾攢鈹€ roster.go       # 榛樿 Agent 鑺卞悕鍐岋紙7 瑙掕壊锛?
鈹?  鈹?  鈹斺攢鈹€ topics.go       # 瀛愪富棰樻彁鍙?

鈹?  鈹溾攢鈹€ middleware/middleware.go  # 娲嬭懕閾? Timeout/Retry/Logging/CostGuard

鈹?  鈹溾攢鈹€ circuitbreaker/
鈹?  鈹?  鈹溾攢鈹€ circuitbreaker.go  # Breaker 鐘舵€佹満 + AgentBreaker
鈹?  鈹?  鈹斺攢鈹€ window.go          # Window 婊戝姩绐楀彛缁熻寮曟搸

鈹?  鈹溾攢鈹€ session/
鈹?  鈹?  鈹溾攢鈹€ session.go      # SessionStore锛團ork/Rollback/Clone/Snapshot锛?
鈹?  鈹?  鈹溾攢鈹€ query.go        # 鏌ヨ鏂规硶锛圱reeString/GetSmartest/Save/Load锛?
鈹?  鈹?  鈹溾攢鈹€ memory.go       # MemoryStore锛堢煡璇嗘潯鐩?CRUD + SHA256锛?
鈹?  鈹?  鈹斺攢鈹€ memory_manager.go # MemoryManager锛堝瀛樺偍绠＄悊 + 纾佺洏鎸佷箙鍖栵級

鈹?  鈹溾攢鈹€ scheduler/
鈹?  鈹?  鈹溾攢鈹€ scheduler.go    # Daemon锛堝畾鏃朵换鍔¤皟搴﹀櫒锛?
鈹?  鈹?  鈹斺攢鈹€ cron.go         # Cron 瑙ｆ瀽鍣紙nextFire/matchField锛?

鈹?  鈹溾攢鈹€ pipeline/
鈹?  鈹?  鈹溾攢鈹€ pipeline.go     # Pipeline 寮曟搸锛堝闃舵娴佹按绾匡級
鈹?  鈹?  鈹斺攢鈹€ gate.go         # Gate 璇勫閫昏緫

鈹?  鈹溾攢鈹€ harness/
鈹?  鈹?  鈹溾攢鈹€ harness.go      # Harness 鎺ュ彛 + Input/Output/Env/Capabilities
鈹?  鈹?  鈹溾攢鈹€ harness_impls.go # ReviewHarness/TestHarness/ResearchHarness/ShellHarness
鈹?  鈹?  鈹溾攢鈹€ coder.go        # CoderHarness锛坱ool loop: read_file鈫抴rite_file鈫抔it_diff锛?
鈹?  鈹?  鈹斺攢鈹€ coder_test.go   # CoderHarness 闆嗘垚娴嬭瘯

鈹?  鈹溾攢鈹€ tools/
鈹?  鈹?  鈹溾攢鈹€ tool.go         # Tool 鎺ュ彛 + Registry + ParseToolCalls
鈹?  鈹?  鈹溾攢鈹€ file_tools.go   # ReadFileTool + WriteFileTool锛坮esolveWithinWorkspace锛?
鈹?  鈹?  鈹溾攢鈹€ git_tools.go    # GitDiffTool锛堝彧璇?diff锛?
鈹?  鈹?  鈹斺攢鈹€ tool_test.go    # 16 涓崟鍏冩祴璇曪紙鍗忚/鏉冮檺/璺緞/娉ㄥ唽琛級

鈹?  鈹溾攢鈹€ watcher/watcher.go         # 鏂囦欢鐩戝惉锛堣疆璇?+ debounce锛?
鈹?  鈹斺攢鈹€ watchrunner/runner.go      # 鐩戝惉鈫扨ipeline 妗ユ帴 + DAG YAML 鍔犺浇

鈹溾攢鈹€ config/config.go               # 閰嶇疆鍔犺浇锛堢幆澧冨彉閲?+ YAML锛?

鈹溾攢鈹€ pipelines/
鈹?  鈹溾攢鈹€ science-paper.yaml         # 绉戝璁烘枃 7 闃舵娴佹按绾?
鈹?  鈹溾攢鈹€ software-watch-feature.yaml # 杞欢鐮斿彂 16 鑺傜偣 DAG
鈹?  鈹斺攢鈹€ dags/three-way-research.yaml # 涓夎矾骞惰璋冪爺 DAG

鈹溾攢鈹€ monitor/dashboard.html         # 瀹炴椂鐩戞帶闈㈡澘
鈹溾攢鈹€ schedule.yaml                  # 瀹氭椂浠诲姟閰嶇疆
鈹溾攢鈹€ .env.example                   # 鐜鍙橀噺妯℃澘
鈹溾攢鈹€ scripts/                       # CubeSandbox 閮ㄧ讲鑴氭湰
鈹溾攢鈹€ README.md
鈹溾攢鈹€ HANDOFF.md
鈹斺攢鈹€ go.mod
```

## 蹇€熷紑濮?

### 1. 璁剧疆 API Key

```powershell
$env:MIMO_API_KEY = "<your-mimo-api-key>"       # 涓荤伀鍔涳紝鍑犵櫨浜?token
$env:DEEPSEEK_API_KEY = "<your-deepseek-key>"   # 澶囩敤锛?-3 浜?token
$env:CLAUDE_API_KEY = "<your-claude-key>"       # 璐ㄩ噺閿氾紙鍙€夛紝鎸備簡鑷姩闄嶇骇锛?
$env:GPT_API_KEY = "<your-openai-key>"          # 璐ㄩ噺閿氾紙鍙€夛級
```

### 2. 缂栬瘧杩愯

```powershell
cd "E:\claude skill\agent-hub"
$env:PATH = "E:\go\bin;$env:PATH"
$env:GOPROXY = "https://goproxy.cn,direct"
go build -o agent-hub.exe ./cmd/hub/

# 涓€鍙ヨ瘽鐮旂┒
.\agent-hub.exe "瀵规瘮 AI Agent 妗嗘灦鐨勬渶鏂拌繘灞?

# 澶氶樁娈垫祦姘寸嚎
.\agent-hub.exe --pipeline pipelines/science-paper.yaml "LoRA vs QLoRA 瀵规瘮鍒嗘瀽"

# 鏂囦欢鐩戝惉 鈫?鑷姩瑙﹀彂 pipeline
.\agent-hub.exe --watch . --pipeline pipelines/software-watch-feature.yaml

# 鏌ョ湅 Session 鏍?
.\agent-hub.exe --sessions
```

## 鏍稿績鑳藉姏

### 浜斿眰鏋舵瀯

| 灞?| 缁勪欢 | 鏍稿績绫诲瀷 |
|----|------|---------|
| 澶ц剳 | Coordinator | 鐩爣鎷嗚В + SelfReview 鑷富鍐崇瓥 |
| 璋冨害 | DAG Engine + Pool | 鎷撴墤鎺掑簭骞惰 + 5 绉嶈礋杞藉潎琛?|
| 鎵ц | Harness + Tools | 5 涓?Harness + 3 涓湡瀹炲伐鍏?|
| 璁板繂 | SessionStore + MemoryStore | Fork/Rollback/Clone/Snapshot + 鎸佷箙鐭ヨ瘑搴?|
| 鍩虹 | Sandbox paths + Watcher | worktree 闅旂 + opt-in sandbox gates + 鏂囦欢鐩戝惉 |

### Harness 鎵ц鍐呮牳锛? 涓級

| Harness | 瑙掕壊 | 鎵ц鏂瑰紡 | 宸ュ叿 |
|---------|------|---------|------|
| CoderHarness | coder | tool loop锛堟渶澶?5 杞級| read_file, write_file, git_diff |
| ReviewHarness | reviewer | LLM 璐ㄩ噺璇勫 | 鈥?|
| TestHarness | tester | go build + go vet + go test | 鈥?|
| ResearchHarness | researcher | LLM 娣卞害鐮旂┒ | 鈥?|
| ShellHarness | experimenter | 娌欑洅鍐?shell 鎵ц | 鈥?|

### 鐪熷疄宸ュ叿绯荤粺锛坴1锛?

| 宸ュ叿 | 鍔熻兘 | 瀹夊叏绾︽潫 |
|------|------|---------|
| read_file | 璇?workspace 鍐呮枃浠?| lexical + symlink/reparse-aware workspace confinement |
| write_file | 鍐?workspace 鍐呮枃浠?| lexical + existing-parent symlink/reparse-aware workspace confinement |
| git_diff | 鍙 git diff | 鏃犲嵄闄╁瓙鍛戒护 |

**鏉冮檺鍒ゅ畾**: `Capabilities 鈭?AgentSpec.Tools 鈫?鏈€缁堝伐鍏烽泦`

### 涓棿浠舵磱钁遍摼

```
Logging(pre) 鈫?Timeout(120s) 鈫?Retry(2娆? 鎸囨暟閫€閬? 鈫?CostGuard(16k token) 鈫?Worker
                                                                                    鈫?
Logging(post) 鈫?Timeout(post) 鈫?Retry(post) 鈫?CostGuard(post) 鈫愨攢鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€ 杩斿洖
```

### 鍥涙ā鍨嬫櫤鑳借矾鐢?

| 璺敱 | 妯″瀷閾?| 绛栫暐 |
|------|--------|------|
| RoutePrimary | MiMo 鈫?DeepSeek | 涓荤伀鍔涗紭鍏?|
| RouteQuality | Claude 鈫?GPT 鈫?闄嶇骇鍒?RoutePrimary | 璐ㄩ噺閿?+ 鍏滃簳 |

## 褰撳墠娴嬭瘯瑕嗙洊鎽樿

| 灞傜骇 | 娴嬭瘯鏂囦欢 | 瑕嗙洊鐐?|
|------|---------|--------|
| tools | tool_test.go | ParseToolCalls 鍗忚/workspace 闅旂/娉ㄥ唽琛?|
| worker | registry_test.go | Capability 鈭?Tools 杩囨护 |
| harness | coder_test.go | CoderHarness tool loop 闆嗘垚 |
| 鍏ㄩ」鐩?| go build ./... | 缂栬瘧楠岃瘉 |

## CloudWeGo 涓冩ā寮忔槧灏?

| 妯″紡 | 鏉ユ簮 | agent-hub 瀹炵幇 |
|------|------|---------------|
| 娲嬭懕涓棿浠堕摼 | Kitex/Volo | middleware.Chain() + 5 绉嶄腑闂翠欢 |
| 鏈嶅姟鍙戠幇 + 璐熻浇鍧囪　 | Kitex | Agent 鑺卞悕鍐?+ 5 绉?LB |
| 鍙屽眰鐔旀柇 + 婊戝姩绐楀彛 | Kitex | 涓夊眰 AgentBreaker + 2000 妗剁獥鍙?|
| 閲嶈瘯绛栫暐 | Kitex | Retry + BackupRequest 涓棿浠?|
| 浜嬩欢椹卞姩 I/O | Netpoll | DAG 鎷撴墤鎺掑簭 + goroutine 骞惰 |
| Suite 鑳藉姏鍖?| Kitex | AgentSpec 鍙粍鍚?Roster |
| Sonic JIT 浼樺寲 | Sonic | 娑堟伅姹?+ 闆舵嫹璐濅笂涓嬫枃 |

## Roadmap

- [x] Go 椤圭洰楠ㄦ灦 + 鏍稿績鎺ュ彛
- [x] DAG 鎷撴墤鎺掑簭骞惰璋冨害寮曟搸
- [x] 鍥涙ā鍨嬬粺涓€瀹㈡埛绔?+ 鏅鸿兘璺敱
- [x] 娲嬭懕涓棿浠堕摼锛圱imeout/Retry/Logging/CostGuard锛?
- [x] 婊戝姩绐楀彛鐔旀柇鍣紙涓夊眰锛?
- [x] Coordinator 鐩爣鎷嗚В + Agent 鑺卞悕鍐?
- [x] SandboxWorker锛堜唬鐮佽矾寰?+ 鍗曟矙鐩?MCP smoke锛沴ive 鍙?worker gate 寰呭畬鏁?transcript锛?
- [x] Session 璁板繂鏍戯紙Fork/Rollback/Clone/Snapshot锛?
- [x] MemoryStore 鎸佷箙鐭ヨ瘑搴?
- [x] Worker 姹犲寲 + 5 绉嶈礋杞藉潎琛?
- [x] Pipeline 澶氶樁娈垫祦姘寸嚎 + Gate 璇勫
- [x] Coordinator SelfReview 鑷富鍐崇瓥
- [x] 绉戝璁烘枃 Pipeline锛? 闃舵锛?
- [x] 杞欢鐮斿彂 DAG锛?6 鑺傜偣锛?
- [x] Watch 妯″紡锛堟枃浠剁洃鍚?鈫?鑷姩瑙﹀彂锛?
- [x] 鏂板/杩戞湡妯″潡鎸夎亴璐ｆ媶鍒嗗苟灏介噺淇濇寔 <300 琛岋紱鍘嗗彶澶ф枃浠朵粛鎸夎杽鎺ョ嚎銆侀€愭鎷嗗垎澶勭悊
- [x] Harness 鎺ュ彛 + 5 涓疄鐜?
- [x] Tool 鎺ュ彛 + 3 涓湡瀹炲伐鍏?
- [x] Capabilities 鈭?Tools 鏉冮檺鏀跺彛
- [x] workspace 璺緞瀹夊叏闅旂锛坙exical + symlink/reparse-aware confinement锛?
- [x] 鏍稿績 tools/worker/harness 娴嬭瘯瑕嗙洊
