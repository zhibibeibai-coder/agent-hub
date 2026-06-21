package worker

import (
	"strings"
	"time"
)

type fileWorkerRegistry struct {
	Workers []fileWorkerRegistration `json:"workers"`
}

type fileWorkerRegistration struct {
	Name            string `json:"name"`
	Type            string `json:"type"`
	Backend         string `json:"backend,omitempty"`
	LastHeartbeat   string `json:"last_heartbeat"`
	ContractVersion string `json:"contract_version,omitempty"`
	Health          string `json:"health,omitempty"`
	Readiness       string `json:"readiness,omitempty"`
	LaunchRequestID string `json:"launch_request_id,omitempty"`
	Provisioner     string `json:"provisioner,omitempty"`
	ProvisionedAt   string `json:"provisioned_at,omitempty"`
	SandboxTemplate string `json:"sandbox_template,omitempty"`
	LastSandboxID   string `json:"last_sandbox_id,omitempty"`
}

func registrationIsExpired(registration fileWorkerRegistration, now time.Time, ttl time.Duration) bool {
	if ttl <= 0 || strings.TrimSpace(registration.LastHeartbeat) == "" {
		return false
	}
	heartbeat, err := time.Parse(time.RFC3339, registration.LastHeartbeat)
	if err != nil {
		return true
	}
	return now.Sub(heartbeat) > ttl
}
