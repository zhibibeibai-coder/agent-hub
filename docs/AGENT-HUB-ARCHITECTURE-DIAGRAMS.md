# Agent Hub Architecture Diagrams

杩欎唤鏂囨。鏄睍绀虹敤鍥惧唽銆傚畠鍙礋璐ｆ妸 Agent Hub 鐨勪骇鍝佺粨鏋勮娓呮锛屼笉鏇夸唬 `REVIEW-BASELINE.md` 鐨勮瘉鎹竟鐣屻€?
## 涓€鍥惧畾浣?
```mermaid
flowchart TD
    User["鐢ㄦ埛锛氫竴澹颁护涓?] --> Receptionist["Receptionist / Task Hall\n鐞嗚В鎰忓浘銆佸垱寤?work order銆佺瓑寰呭鎵?]
    Receptionist --> Coordinator["Coordinator\n涓嶅共娲伙紝鍙媶浠诲姟銆佹帓 DAG銆佹淳瑙掕壊"]
    Coordinator --> Pool["Worker Pool\n璋冨害鏃犵姸鎬佹墽琛屾墜"]
    Pool --> W1["Worker A\n闅旂 worktree / sandbox"]
    Pool --> W2["Worker B\n闅旂 worktree / sandbox"]
    Pool --> W3["Worker C\n闅旂 worktree / sandbox"]
    W1 --> Evidence["Checkpoints / Artifacts / NodeRuns"]
    W2 --> Evidence
    W3 --> Evidence
    Evidence --> SessionStore["SessionStore\n淇濆瓨浠诲姟璁板繂銆佹渶鑱槑鐘舵€併€佺瓥鐣ユ寚鏍?]
    SessionStore --> Coordinator
```

涓€鍙ヨ瘽璁叉硶锛氱敤鎴峰彧闈㈠鎺ュ緟鍛橈紱Coordinator 鍙仛瑙勫垝鍜岃皟搴︼紱Worker 鏄彲閿€姣佺殑鍙屾墜锛涗换鍔¤蹇嗗拰璇佹嵁鍥炲埌 SessionStore銆?
## 鍥涘眰瑙ｈ€?
```mermaid
flowchart TB
    L1["绗竴灞傦細Agent + 娌欑洅瑙ｈ€nAgent 鏄ぇ鑴戯紝娌欑洅鏄弻鎵?] --> L2["绗簩灞傦細Coordinator 璋冨害缂栨帓\n1 涓€绘寚鎸?+ 澶氫釜涓氬姟 Agent"]
    L2 --> L3["绗笁灞傦細Session 璁板繂鏍慭nfork / rollback / clone / smartest checkpoint"]
    L3 --> L4["绗洓灞傦細SessionStore 浜戠璁板繂\nAgent 鍜?Worker 閮戒笉缁戝畾闀挎湡鏈湴鐘舵€?]

    L1 -.鏍稿績杈圭晫.-> B1["鎬濊€冮€昏緫涓嶈鎵ц鐜姹℃煋"]
    L2 -.鏍稿績杈圭晫.-> B2["Coordinator 涓嶅啓浠ｇ爜銆佷笉璺戞祴璇曘€佷笉鏌ヨ祫鏂?]
    L3 -.鏍稿績杈圭晫.-> B3["鍚屼竴 Agent 鍙互鍚屾椂璺戝涓?Session"]
    L4 -.鏍稿績杈圭晫.-> B4["鍘嗗彶鐘舵€佸彲澶嶅埗銆佸彲鎭㈠銆佸彲澶嶇敤"]
```

灞曠ず鏃跺彲浠ュ己璋冿細Agent 璐熻矗鈥滄垜鏄皝鈥濓紝Session 璐熻矗鈥滄垜鍦ㄥ仛浠€涔堚€濓紝SessionStore 璐熻矗鈥滀粈涔堟椂鍊欑殑鎴戞渶鑱槑鈥濄€?
## 涓夊眰璋冨害缁撴瀯

```mermaid
flowchart TB
    subgraph Definition["瀹氫箟灞傦細DAG 涓氬姟娴佺▼瀹氫箟"]
        DAG["鑺傜偣銆佷緷璧栥€佸苟琛屽垎鏀€佹眹鎬婚€昏緫"]
        Policy["澶辫触閲嶈瘯銆佹ā鍨嬨€佽鑹层€佹妧鑳姐€丼ession 鎭㈠鐐广€佹墽琛岀幆澧?]
    end

    subgraph Control["涓绘帶灞傦細璋冨害鏈嶅姟鍣?]
        Hall["Receptionist / Work Order"]
        Engine["Coordinator / DAGEngine"]
        Lifecycle["Worker 鐢熷懡鍛ㄦ湡銆佺姸鎬佽拷韪€佹棩蹇楁寚鏍?]
    end

    subgraph Execution["鎵ц灞傦細鎵归噺 Worker"]
        Harness["Agent Harness"]
        Model["Claude Code / Codex / pi"]
        Skills["Skills / Tools / MCP"]
        Workspace["worktree / sandbox / VM"]
    end

    DAG --> Engine
    Policy --> Engine
    Hall --> Engine
    Engine --> Lifecycle
    Lifecycle --> Harness
    Harness --> Model
    Harness --> Skills
    Harness --> Workspace
```

杩欏紶鍥剧敤浜庤В閲娾€滃畾涔夋€庝箞鍋氥€佷富鎺ф€庝箞娲俱€佹墽琛屽眰鎬庝箞骞叉椿鈥濄€?
## managed agents 鍏ā鍧楁槧灏?
```mermaid
mindmap
  root((Agent Hub))
    agents
      "瑙掕壊鑺卞悕鍐?
      "prompt / model / tools / MCP"
    environments
      "worktree"
      "container"
      "CubeSandbox / VM"
    sessions
      "鍔ㄦ€佷换鍔′笂涓嬫枃"
      "鍚屼竴 Agent 澶?Session"
    skills
      "鍙寕杞借兘鍔涘寘"
      "鎸夎鑹茬粍鍚?
    memorystores
      "闀挎湡璁板繂"
      "鎸傚埌 Session / 浠诲姟"
    vaults
      "鍑嵁杈圭晫"
      "Git SSH / API Key"
```

鍙ｅ緞鎻愰啋锛氳繖浜涙槸浜у搧杈圭晫鏄犲皠锛屼笉鏄０绉板凡缁忓畬鎴愪簯绔?managed agents 骞冲彴銆?
## 杞欢鐮斿彂 DAG

```mermaid
flowchart LR
    Start["start"] --> Intake["intake"]
    Intake --> Scan["repo_scan"]
    Scan --> Plan["plan"]
    Plan --> Split["task_split"]

    Split --> CodeA["code_A\nisolated worktree"]
    Split --> CodeB["code_B\nisolated worktree"]
    Split --> CodeC["code_C\nisolated worktree"]

    CodeA --> ReviewA["review_A"]
    CodeB --> ReviewB["review_B"]
    CodeC --> ReviewC["review_C"]

    ReviewA --> TestA["test_A"]
    ReviewB --> TestB["test_B"]
    ReviewC --> TestC["test_C"]

    TestA --> Integrate["integrate"]
    TestB --> Integrate
    TestC --> Integrate
    Integrate --> Final["final_review"]
    Final --> Summary["summarize"]
```

褰撳墠鍙锛氬凡鏈?test-local task-hall approval 杞欢娴併€亀orktree isolation銆乿erification-gated clean merge銆乫ake-harness 16-node flow 璇佹嵁銆?
褰撳墠涓嶈兘璇达細宸茬粡璇佹槑鐪熷疄鐢熶骇绾?coding/review/test 浜や粯璐ㄩ噺銆?
## Deep Research DAG

```mermaid
flowchart LR
    Start["start"] --> Split["topic_split"]

    Split --> SearchA["search_A"]
    Split --> SearchB["search_B"]
    Split --> SearchC["search_C"]

    SearchA --> DigestA["digest_A"]
    SearchB --> DigestB["digest_B"]
    SearchC --> DigestC["digest_C"]

    DigestA --> Synth["synthesize"]
    DigestB --> Synth
    DigestC --> Synth

    Synth --> Report["Markdown report"]
    Synth --> Bundle["source notes / material bundle"]
    Report --> Slides["slides_or_brief"]
```

褰撳墠鍙锛氬凡鏈?fake-harness branch concurrency銆乧heckpoint lineage銆乺eport/material artifact evidence銆?
褰撳墠涓嶈兘璇达細宸茬粡璇佹槑鐪熷疄 web/source retrieval 璐ㄩ噺鎴栨渶缁堢爺绌舵姤鍛婅川閲忋€?
## Token policy 闂幆

```mermaid
flowchart LR
    History["鍘嗗彶 checkpoint metrics"] --> Policy["Token policy decision"]
    Feedback["鐢ㄦ埛鍙嶉"] --> Policy
    Metrics["tokens / success / degraded / duration"] --> Policy
    Policy --> Model["ModelOverride"]
    Policy --> Retry["semantic_review 鎶戝埗鐩茬洰 retry"]
    Policy --> Evidence["NodeRunRecord / task summary evidence"]
```

褰撳墠鍙锛氱涓€鐗堝眬閮ㄩ棴鐜凡缁忓奖鍝嶆ā鍨嬮€夋嫨锛屽苟鑳介€氳繃 `semantic_review` 褰卞搷 recovery retry銆?
褰撳墠涓嶈兘璇达細瀹屾暣 graph-wide token-efficiency engine銆佽嚜鍔?replacement execution銆佸畬鏁?checkpoint orchestration 宸插畬鎴愩€?
## 灞曠ず杈圭晫

- 榛樿灞曠ず涓嶈璺?live CubeSandbox parallel smoke銆?- single CubeSandbox stdio MCP smoke 鏈夐€氳繃璁板綍銆?- two-worker live CubeSandbox DAG sibling smoke銆乧ancellation/release smoke銆乴aunch provisioning smoke 鍙湁 opt-in gate锛涘綋鍓嶅睍绀哄寘娌℃湁瀹屾暣 PASS transcript锛屽浘閲屼笉鑳芥妸瀹冧滑褰撲綔宸茶瘉鏄庣殑 live smoke銆?- Docker/CubeSandbox provisioning controller 浠嶆湭瀹屾垚銆?- 杩欎簺鍥炬槸浜у搧鏋舵瀯鍥撅紝涓嶆槸楠屾敹璇佹嵁銆?