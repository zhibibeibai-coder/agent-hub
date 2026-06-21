package main

import (
	"fmt"
	"os"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
)

func cmdShowSessions() {
	store := session.NewStore()
	sessionTreePath := config.SessionStorePathFromEnv()
	if err := store.Load(sessionTreePath); err != nil {
		fmt.Printf("No saved session tree yet. Run a task first!\n  Path: %s\n  Error: %v\n", sessionTreePath, err)
		return
	}
	fmt.Println("=== Session Tree ===\n" + store.TreeString())
	fmt.Println("\n=== Agent Head Pointers ===" + store.HeadString())
	fmt.Println("\n=== Snapshots (forkable peak-intelligence states) ===")
	store.ForEachNode(func(n *session.Node) {
		if !n.HasSnapshot() {
			return
		}
		tags := ""
		if len(n.Tags) > 0 {
			tags = fmt.Sprintf(" [%v]", n.Tags)
		}
		fmt.Printf("  %s%s - %d tokens, agent: %s, goal: %s\n",
			n.ID, tags, n.State.TokensUsed, n.State.AgentName, truncateStr(n.State.Goal, 60))
	})
}

func cmdFork(sourceID, goal string) {
	if goal == "" {
		fmt.Fprintf(os.Stderr, "Usage: agent-hub --fork <session-id> --goal \"new goal\"\n")
		os.Exit(1)
	}
	store := session.NewStore()
	sessionTreePath := config.SessionStorePathFromEnv()
	if err := store.Load(sessionTreePath); err != nil {
		fmt.Fprintf(os.Stderr, "No saved session tree: %v\n", err)
		os.Exit(1)
	}
	newID, err := store.CloneSession(sourceID, goal)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Fork failed: %v\n", err)
		os.Exit(1)
	}
	_ = store.Save(sessionTreePath)
	fmt.Printf("Forked from %s -> %s\nGoal: %s\n\nUpdated session tree:\n%s\n\n",
		sourceID, newID, goal, store.TreeString())
	fmt.Printf("Now run:\n  agent-hub \"%s\"\n", goal)
}
