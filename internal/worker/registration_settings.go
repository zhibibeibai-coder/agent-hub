package worker

import (
	"fmt"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func workerSettingsFromRegistration(registration fileWorkerRegistration) config.WorkerSettings {
	workerType := strings.ToLower(strings.TrimSpace(registration.Type))
	if workerType == "" {
		workerType = "auto"
	}
	return config.WorkerSettings{
		Name:            strings.TrimSpace(registration.Name),
		Type:            workerType,
		ContractVersion: strings.TrimSpace(registration.ContractVersion),
	}
}

func workerSettingsKeyPart(worker config.WorkerSettings) string {
	return strings.Join([]string{
		strings.TrimSpace(worker.Name),
		strings.TrimSpace(worker.Type),
		strings.TrimSpace(worker.ContractVersion),
	}, ":")
}

func errorFromLifecycleEvent(event WorkerLifecycleEvent) error {
	if strings.TrimSpace(event.Error) == "" {
		return nil
	}
	return fmt.Errorf("%s", event.Error)
}

func backendFromRegistration(registration fileWorkerRegistration) types.BackendType {
	if strings.EqualFold(strings.TrimSpace(registration.Type), "worker-process") {
		switch types.BackendType(strings.TrimSpace(registration.Backend)) {
		case types.BackendGoroutine:
			return types.BackendGoroutine
		case types.BackendSandbox:
			return types.BackendSandbox
		}
	}
	return backendFromRegistrationType(registration.Type)
}

func backendFromRegistrationType(workerType string) types.BackendType {
	switch strings.ToLower(strings.TrimSpace(workerType)) {
	case "goroutine":
		return types.BackendGoroutine
	case "sandbox":
		return types.BackendSandbox
	default:
		return ""
	}
}

func validateRegistrationContract(registration fileWorkerRegistration) error {
	return validateWorkerRegistrationContract(
		registration.Name,
		registration.Type,
		registration.ContractVersion,
		registration.Health,
		registration.Readiness,
	)
}
