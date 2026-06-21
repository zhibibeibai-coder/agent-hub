package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
)

const DefaultMemoryStoreDir = "memory-stores"

var DefaultSessionStorePath = filepath.Join(DefaultMemoryStoreDir, "session-tree.json")
var DefaultNodeRunLedgerPath = filepath.Join(DefaultMemoryStoreDir, "node-run-ledger.json")
var DefaultReceptionistStatePath = filepath.Join(DefaultMemoryStoreDir, "receptionist-state.json")

type HubConfig struct {
	LLM            llm.Config             `yaml:"llm"`
	Hub            HubSettings            `yaml:"hub"`
	Workers        []WorkerSettings       `yaml:"workers"`
	CubeSandbox    CubeSandboxSettings    `yaml:"cubesandbox"`
	MCP            MCPSettings            `yaml:"mcp"`
	WorkerRoster   WorkerRosterSettings   `yaml:"worker_roster"`
	WorkerRegistry WorkerRegistrySettings `yaml:"worker_registry"`
	WorkerLaunch   WorkerLaunchSettings   `yaml:"worker_launch"`
	WorkerProcess  WorkerProcessSettings  `yaml:"worker_process"`
	Memory         MemoryStoreSettings    `yaml:"memory"`
	Session        SessionStoreSettings   `yaml:"session"`
	Vault          VaultSettings          `yaml:"vault"`
	RunLedger      NodeRunLedgerSettings  `yaml:"run_ledger"`
}

type CubeSandboxSettings struct {
	APIURL     string `yaml:"api_url"`
	APIKey     string `yaml:"api_key"`
	TemplateID string `yaml:"template_id"`
}

type MCPSettings struct {
	EnableLocalProcess bool          `yaml:"enable_local_process"`
	AllowedCommands    []string      `yaml:"allowed_commands"`
	StopTimeout        time.Duration `yaml:"stop_timeout"`
}

type SessionStoreSettings struct {
	Path  string `yaml:"path"`
	URL   string `yaml:"url"`
	Token string `yaml:"token"`
}

type NodeRunLedgerSettings struct {
	Path string `yaml:"path"`
}

type MemoryStoreSettings struct {
	Dir string `yaml:"dir"`
}

type WorkerRosterSettings struct {
	Path         string        `yaml:"path"`
	PollInterval time.Duration `yaml:"poll_interval"`
}

type WorkerRegistrySettings struct {
	Path         string        `yaml:"path"`
	PollInterval time.Duration `yaml:"poll_interval"`
	TTL          time.Duration `yaml:"ttl"`
}

type WorkerLaunchSettings struct {
	RequestPath string        `yaml:"request_path"`
	StatusPath  string        `yaml:"status_path"`
	WaitTimeout time.Duration `yaml:"wait_timeout"`
}

type HubSettings struct {
	DefaultTimeout   time.Duration `yaml:"default_timeout"`
	MaxRetries       int           `yaml:"max_retries"`
	RetryBaseBackoff time.Duration `yaml:"retry_base_backoff"`
	MaxTokensPerTask int           `yaml:"max_tokens_per_task"`
	WorkerCount      int           `yaml:"worker_count"`
	PoolSize         int           `yaml:"pool_size"`   // max concurrent tasks (0 = 2x worker_count)
	LBStrategy       string        `yaml:"lb_strategy"` // least_in_flight | round_robin | consistent_hash | weighted_random
	BackendPolicy    string        `yaml:"backend_policy"`
}

func DefaultHubConfig() HubConfig {
	return HubConfig{
		Hub: HubSettings{
			DefaultTimeout:   120 * time.Second,
			MaxRetries:       2,
			RetryBaseBackoff: 2 * time.Second,
			MaxTokensPerTask: 16000,
			WorkerCount:      3,
			PoolSize:         6,
			LBStrategy:       "least_in_flight",
			BackendPolicy:    "sandbox_first",
		},
		Workers: []WorkerSettings{
			{Name: "worker-1", Type: "goroutine"},
			{Name: "worker-2", Type: "goroutine"},
			{Name: "worker-3", Type: "goroutine"},
		},
		MCP: MCPSettings{
			EnableLocalProcess: false,
			StopTimeout:        2 * time.Second,
		},
		WorkerRoster: WorkerRosterSettings{
			PollInterval: 5 * time.Second,
		},
		WorkerRegistry: WorkerRegistrySettings{
			PollInterval: 5 * time.Second,
			TTL:          30 * time.Second,
		},
		Memory: MemoryStoreSettings{
			Dir: DefaultMemoryStoreDir,
		},
		Session: SessionStoreSettings{
			Path: DefaultSessionStorePath,
		},
		RunLedger: NodeRunLedgerSettings{
			Path: DefaultNodeRunLedgerPath,
		},
	}
}

func SessionStorePathFromEnv() string {
	if sessionPath := strings.TrimSpace(os.Getenv("SESSION_STORE_PATH")); sessionPath != "" {
		return sessionPath
	}
	return filepath.Join(MemoryStoreDirFromEnv(), "session-tree.json")
}

func ReceptionistStatePathFromEnv() string {
	if statePath := strings.TrimSpace(os.Getenv("RECEPTIONIST_STATE_PATH")); statePath != "" {
		return statePath
	}
	return filepath.Join(MemoryStoreDirFromEnv(), "receptionist-state.json")
}

func MemoryStoreDirFromEnv() string {
	if memoryDir := strings.TrimSpace(os.Getenv("MEMORY_STORE_DIR")); memoryDir != "" {
		return memoryDir
	}
	return DefaultMemoryStoreDir
}

func LoadFromEnv() (HubConfig, error) {
	cfg := DefaultHubConfig()

	cfg.LLM.MiMoAPIKey = os.Getenv("MIMO_API_KEY")
	cfg.LLM.MiMoBaseURL = orDefault(os.Getenv("MIMO_BASE_URL"), "https://api.xiaomimimo.com/anthropic")

	cfg.LLM.DeepSeekAPIKey = os.Getenv("DEEPSEEK_API_KEY")
	cfg.LLM.DeepSeekBaseURL = orDefault(os.Getenv("DEEPSEEK_BASE_URL"), "https://api.deepseek.com")

	cfg.LLM.ClaudeAPIKey = os.Getenv("CLAUDE_API_KEY")
	cfg.LLM.ClaudeBaseURL = orDefault(os.Getenv("CLAUDE_BASE_URL"), "https://api.anthropic.com")

	cfg.LLM.GPTAPIKey = os.Getenv("GPT_API_KEY")
	cfg.LLM.GPTBaseURL = orDefault(os.Getenv("GPT_BASE_URL"), "https://api.openai.com")

	if cfg.LLM.MiMoAPIKey == "" && cfg.LLM.DeepSeekAPIKey == "" &&
		cfg.LLM.ClaudeAPIKey == "" && cfg.LLM.GPTAPIKey == "" {
		return cfg, fmt.Errorf("at least one LLM API key must be set via env vars:\n  MIMO_API_KEY\n  DEEPSEEK_API_KEY\n  CLAUDE_API_KEY\n  GPT_API_KEY")
	}

	cfg.CubeSandbox.APIURL = orDefault(os.Getenv("CUBE_API_URL"), "")
	cfg.CubeSandbox.APIKey = orDefault(os.Getenv("CUBE_API_KEY"), "dummy")
	cfg.CubeSandbox.TemplateID = orDefault(os.Getenv("CUBE_TEMPLATE_ID"), "")
	if memoryDir := strings.TrimSpace(os.Getenv("MEMORY_STORE_DIR")); memoryDir != "" {
		cfg.Memory.Dir = memoryDir
		cfg.Session.Path = filepath.Join(memoryDir, "session-tree.json")
		cfg.RunLedger.Path = filepath.Join(memoryDir, "node-run-ledger.json")
	}

	cfg.MCP.EnableLocalProcess = parseBoolEnv("MCP_ENABLE_LOCAL_PROCESS", cfg.MCP.EnableLocalProcess)
	if allowed := strings.TrimSpace(os.Getenv("MCP_ALLOWED_COMMANDS")); allowed != "" {
		cfg.MCP.AllowedCommands = splitCSV(allowed)
	}
	if stopTimeout := strings.TrimSpace(os.Getenv("MCP_STOP_TIMEOUT")); stopTimeout != "" {
		if parsed, err := time.ParseDuration(stopTimeout); err == nil {
			cfg.MCP.StopTimeout = parsed
		}
	}
	if sessionPath := strings.TrimSpace(os.Getenv("SESSION_STORE_PATH")); sessionPath != "" {
		cfg.Session.Path = sessionPath
	}
	if sessionURL := strings.TrimSpace(os.Getenv("SESSION_STORE_URL")); sessionURL != "" {
		cfg.Session.URL = sessionURL
	}
	if sessionToken := strings.TrimSpace(os.Getenv("SESSION_STORE_TOKEN")); sessionToken != "" {
		cfg.Session.Token = sessionToken
	}
	if ledgerPath := strings.TrimSpace(os.Getenv("NODE_RUN_LEDGER_PATH")); ledgerPath != "" {
		cfg.RunLedger.Path = ledgerPath
	}
	if rosterPath := strings.TrimSpace(os.Getenv("WORKER_ROSTER_PATH")); rosterPath != "" {
		cfg.WorkerRoster.Path = rosterPath
	}
	if rosterPoll := strings.TrimSpace(os.Getenv("WORKER_ROSTER_POLL")); rosterPoll != "" {
		if parsed, err := time.ParseDuration(rosterPoll); err == nil {
			cfg.WorkerRoster.PollInterval = parsed
		}
	}
	if registryPath := strings.TrimSpace(os.Getenv("WORKER_REGISTRY_PATH")); registryPath != "" {
		cfg.WorkerRegistry.Path = registryPath
	}
	if registryPoll := strings.TrimSpace(os.Getenv("WORKER_REGISTRY_POLL")); registryPoll != "" {
		if parsed, err := time.ParseDuration(registryPoll); err == nil {
			cfg.WorkerRegistry.PollInterval = parsed
		}
	}
	if registryTTL := strings.TrimSpace(os.Getenv("WORKER_REGISTRY_TTL")); registryTTL != "" {
		if parsed, err := time.ParseDuration(registryTTL); err == nil {
			cfg.WorkerRegistry.TTL = parsed
		}
	}
	if requestPath := strings.TrimSpace(os.Getenv("WORKER_LAUNCH_REQUEST_PATH")); requestPath != "" {
		cfg.WorkerLaunch.RequestPath = requestPath
	}
	if statusPath := strings.TrimSpace(os.Getenv("WORKER_LAUNCH_STATUS_PATH")); statusPath != "" {
		cfg.WorkerLaunch.StatusPath = statusPath
	}
	if launchWait := strings.TrimSpace(os.Getenv("WORKER_LAUNCH_WAIT")); launchWait != "" {
		if parsed, err := time.ParseDuration(launchWait); err == nil {
			cfg.WorkerLaunch.WaitTimeout = parsed
		}
	}
	applyWorkerProcessEnv(&cfg)
	applyVaultEnv(&cfg)

	return cfg, nil
}

func LoadFromFile(path string) (HubConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return HubConfig{}, fmt.Errorf("read config: %w", err)
	}

	var cfg HubConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return HubConfig{}, fmt.Errorf("parse config: %w", err)
	}

	envCfg, _ := LoadFromEnv()
	if envCfg.LLM.MiMoAPIKey != "" {
		cfg.LLM.MiMoAPIKey = envCfg.LLM.MiMoAPIKey
	}
	if envCfg.LLM.DeepSeekAPIKey != "" {
		cfg.LLM.DeepSeekAPIKey = envCfg.LLM.DeepSeekAPIKey
	}
	if envCfg.LLM.ClaudeAPIKey != "" {
		cfg.LLM.ClaudeAPIKey = envCfg.LLM.ClaudeAPIKey
	}
	if envCfg.LLM.GPTAPIKey != "" {
		cfg.LLM.GPTAPIKey = envCfg.LLM.GPTAPIKey
	}
	if envPresent("MCP_ENABLE_LOCAL_PROCESS") {
		cfg.MCP.EnableLocalProcess = envCfg.MCP.EnableLocalProcess
	}
	if envPresent("MCP_ALLOWED_COMMANDS") && len(envCfg.MCP.AllowedCommands) > 0 {
		cfg.MCP.AllowedCommands = envCfg.MCP.AllowedCommands
	}
	if envPresent("MCP_STOP_TIMEOUT") && envCfg.MCP.StopTimeout > 0 {
		cfg.MCP.StopTimeout = envCfg.MCP.StopTimeout
	}
	if envPresent("SESSION_STORE_PATH") {
		cfg.Session.Path = envCfg.Session.Path
	}
	if envPresent("SESSION_STORE_URL") {
		cfg.Session.URL = envCfg.Session.URL
	}
	if envPresent("SESSION_STORE_TOKEN") {
		cfg.Session.Token = envCfg.Session.Token
	}
	if envPresent("NODE_RUN_LEDGER_PATH") {
		cfg.RunLedger.Path = envCfg.RunLedger.Path
	}
	if envPresent("WORKER_ROSTER_PATH") {
		cfg.WorkerRoster.Path = envCfg.WorkerRoster.Path
	}
	if envPresent("WORKER_ROSTER_POLL") && envCfg.WorkerRoster.PollInterval > 0 {
		cfg.WorkerRoster.PollInterval = envCfg.WorkerRoster.PollInterval
	}
	if envPresent("WORKER_REGISTRY_PATH") {
		cfg.WorkerRegistry.Path = envCfg.WorkerRegistry.Path
	}
	if envPresent("WORKER_REGISTRY_POLL") && envCfg.WorkerRegistry.PollInterval > 0 {
		cfg.WorkerRegistry.PollInterval = envCfg.WorkerRegistry.PollInterval
	}
	if envPresent("WORKER_REGISTRY_TTL") && envCfg.WorkerRegistry.TTL > 0 {
		cfg.WorkerRegistry.TTL = envCfg.WorkerRegistry.TTL
	}
	if envPresent("WORKER_LAUNCH_REQUEST_PATH") {
		cfg.WorkerLaunch.RequestPath = envCfg.WorkerLaunch.RequestPath
	}
	if envPresent("WORKER_LAUNCH_STATUS_PATH") {
		cfg.WorkerLaunch.StatusPath = envCfg.WorkerLaunch.StatusPath
	}
	if envPresent("WORKER_LAUNCH_WAIT") && envCfg.WorkerLaunch.WaitTimeout > 0 {
		cfg.WorkerLaunch.WaitTimeout = envCfg.WorkerLaunch.WaitTimeout
	}
	applyWorkerProcessEnvOverrides(&cfg, envCfg)
	applyVaultEnvOverrides(&cfg, envCfg)
	if envPresent("MEMORY_STORE_DIR") {
		cfg.Memory.Dir = envCfg.Memory.Dir
		if !envPresent("SESSION_STORE_PATH") {
			cfg.Session.Path = filepath.Join(envCfg.Memory.Dir, "session-tree.json")
		}
		if !envPresent("NODE_RUN_LEDGER_PATH") {
			cfg.RunLedger.Path = filepath.Join(envCfg.Memory.Dir, "node-run-ledger.json")
		}
	}

	return cfg, nil
}

func orDefault(val, def string) string {
	if val == "" {
		return def
	}
	return val
}

func parseBoolEnv(key string, def bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if value == "" {
		return def
	}
	return value == "1" || value == "true" || value == "yes" || value == "on"
}

func envPresent(key string) bool {
	_, ok := os.LookupEnv(key)
	return ok
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
