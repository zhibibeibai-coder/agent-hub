package config

import (
	"os"
	"strings"
)

type VaultSettings struct {
	URL   string `yaml:"url"`
	Token string `yaml:"token"`
}

func applyVaultEnv(cfg *HubConfig) {
	if vaultURL := strings.TrimSpace(os.Getenv("VAULT_URL")); vaultURL != "" {
		cfg.Vault.URL = vaultURL
	}
	if vaultToken := strings.TrimSpace(os.Getenv("VAULT_TOKEN")); vaultToken != "" {
		cfg.Vault.Token = vaultToken
	}
}

func applyVaultEnvOverrides(cfg *HubConfig, envCfg HubConfig) {
	if envPresent("VAULT_URL") {
		cfg.Vault.URL = envCfg.Vault.URL
	}
	if envPresent("VAULT_TOKEN") {
		cfg.Vault.Token = envCfg.Vault.Token
	}
}
