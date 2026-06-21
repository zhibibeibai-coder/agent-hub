package config

import (
	"os"
	"strings"
	"time"
)

type WorkerProcessSettings struct {
	QueuePath    string        `yaml:"queue_path"`
	StatusPath   string        `yaml:"status_path"`
	AutoDaemon   bool          `yaml:"auto_daemon"`
	ClaimTimeout time.Duration `yaml:"claim_timeout"`
}

func applyWorkerProcessEnv(cfg *HubConfig) {
	if queuePath := strings.TrimSpace(os.Getenv("WORKER_PROCESS_QUEUE_PATH")); queuePath != "" {
		cfg.WorkerProcess.QueuePath = queuePath
	}
	if statusPath := strings.TrimSpace(os.Getenv("WORKER_PROCESS_STATUS_PATH")); statusPath != "" {
		cfg.WorkerProcess.StatusPath = statusPath
	}
	cfg.WorkerProcess.AutoDaemon = parseBoolEnv("WORKER_PROCESS_AUTO_DAEMON", cfg.WorkerProcess.AutoDaemon)
	if claimTimeout := strings.TrimSpace(os.Getenv("WORKER_PROCESS_CLAIM_TIMEOUT")); claimTimeout != "" {
		if parsed, err := time.ParseDuration(claimTimeout); err == nil {
			cfg.WorkerProcess.ClaimTimeout = parsed
		}
	}
}

func applyWorkerProcessEnvOverrides(cfg *HubConfig, envCfg HubConfig) {
	if envPresent("WORKER_PROCESS_QUEUE_PATH") {
		cfg.WorkerProcess.QueuePath = envCfg.WorkerProcess.QueuePath
	}
	if envPresent("WORKER_PROCESS_STATUS_PATH") {
		cfg.WorkerProcess.StatusPath = envCfg.WorkerProcess.StatusPath
	}
	if envPresent("WORKER_PROCESS_AUTO_DAEMON") {
		cfg.WorkerProcess.AutoDaemon = envCfg.WorkerProcess.AutoDaemon
	}
	if envPresent("WORKER_PROCESS_CLAIM_TIMEOUT") && envCfg.WorkerProcess.ClaimTimeout > 0 {
		cfg.WorkerProcess.ClaimTimeout = envCfg.WorkerProcess.ClaimTimeout
	}
}
