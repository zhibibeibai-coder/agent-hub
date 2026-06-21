package main

func (s *receptionistShell) renderHelp() string {
	return `Natural language is the default. Optional controls:
  /swarm          Show local swarm control-plane overview
  /tasks          Show task hall
  /agents         Show Coordinator agent roster, tools, skills, MCP, and models
  /skills         Show Coordinator-declared local skill availability and sources
  /environments   Show worker execution environments and launch lifecycle states
  /vaults         Show redacted credential refs and MCP env-key boundaries
  /pipelines      Show local DAG and stage pipeline template catalog
  /memory-stores  Show durable memory store inventory, counts, and local session/checkpoint refs
  /events [seq:N] Show recent work-order events, or events after a cursor
  /task <id>      Show task detail
  /approve <id>   Approve a waiting task
  /reject <id>    Reject a waiting task
  /cancel <id>    Cancel a queued/running task
  /summary <id>   Summarize current task results
  /replace <id> <node> <goal>
                  Replace a node in a waiting plan or record a rerun intent
  /accept-policy-replacement <id> <node> <goal>
                  Convert a token-policy replacement suggestion into a rerun intent
  /accept-and-rerun-policy-replacement <id> <node> <goal>
                  Accept a token-policy replacement suggestion and execute that node
  /rerun-node <id> <node>
                  Execute one pending replacement node; downstream nodes are not rerun
  /rerun-branch <id> <node>
                  Execute a pending replacement node and recompute ready downstream nodes
  /task-sessions <id>
                  Show task node sessions, checkpoints, agent heads, and run metrics
  /agent-sessions <agent>
                  Show one agent's session tree entries, current head, and local semantic-score state
  /fork-session <id> <node> <goal>
                  Clone a node session into a fresh root session for targeted follow-up
  /rollback-session <id> <node>
                  Move that node agent head back to its recorded session
  /clone-smartest-session <agent> <goal>
                  Clone the local semantic-score session for an agent into a fresh root session
  /fork-task-sessions <id> <goal>
                  Clone every recorded node session for a task into fresh root sessions
  /rollback-task-sessions <id>
                  Move each distinct task agent head back to its recorded node session
  /clone-task-smartest-sessions <id> <goal>
                  Clone the local semantic-score sessions for agents that participated in a task
  /rerun <id>     Re-run a failed/interrupted task
  /help           Show this help
  exit            Close reception desk
`
}
