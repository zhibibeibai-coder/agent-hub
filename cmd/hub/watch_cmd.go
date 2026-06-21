package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/watcher"
	"github.com/zhibibeibai-coder/agent-hub/internal/watchrunner"
	"github.com/zhibibeibai-coder/agent-hub/internal/workspaceignore"
)

// runWatchMode starts file watching and triggers pipeline on changes.
// Wired from main.go when --watch is set.
func runWatchMode(watchDir, pipelinePath string, debounce time.Duration, hub *orchestrator.Hub) {
	if watchDir == "" {
		fmt.Fprintf(os.Stderr, "Error: --watch requires a directory path\n")
		os.Exit(1)
	}
	if _, err := os.Stat(watchDir); err != nil {
		fmt.Fprintf(os.Stderr, "Error: watch directory not found: %s (%v)\n", watchDir, err)
		os.Exit(1)
	}
	if pipelinePath == "" {
		pipelinePath = "pipelines/software-watch-feature.yaml"
	}

	fmt.Printf("=== Agent Hub Watch Mode ===\n")
	fmt.Printf("Directory: %s\n", watchDir)
	fmt.Printf("Pipeline:  %s\n", pipelinePath)
	fmt.Printf("Debounce:  %v\n\n", debounce)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle Ctrl+C
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Println("\nShutting down watcher...")
		cancel()
	}()

	opts := watcher.Options{
		Root:     watchDir,
		Debounce: debounce,
		Ignore:   workspaceignore.DefaultPatterns(),
	}

	runner := watchrunner.NewRunner(hub)
	if err := runner.Run(ctx, opts, pipelinePath); err != nil {
		fmt.Fprintf(os.Stderr, "Watch error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Watcher stopped.")
}
