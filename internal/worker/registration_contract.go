package worker

import (
	"fmt"
	"strings"
)

func validateWorkerRegistrationContract(workerName, workerType, version, health, readiness string) error {
	version = strings.TrimSpace(version)
	if version == "" {
		return nil
	}
	if version != WorkerProcessContractV1 {
		return fmt.Errorf("worker %s declares unsupported contract_version %q", workerName, version)
	}
	if strings.ToLower(strings.TrimSpace(health)) != "healthy" {
		return fmt.Errorf("worker %s declares contract_version %q without healthy health", workerName, version)
	}
	readiness = strings.ToLower(strings.TrimSpace(readiness))
	if strings.EqualFold(strings.TrimSpace(workerType), "worker-process") {
		if readiness != "ready" && readiness != "draining" && readiness != "retired" {
			return fmt.Errorf("worker %s declares contract_version %q with unsupported worker-process readiness %q", workerName, version, readiness)
		}
		return nil
	}
	if readiness != "ready" {
		return fmt.Errorf("worker %s declares contract_version %q without ready readiness", workerName, version)
	}
	return nil
}
