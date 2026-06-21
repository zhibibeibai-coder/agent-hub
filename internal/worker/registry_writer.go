package worker

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func writeWorkerRegistryHeartbeat(path, name, workerType string, at time.Time) error {
	return writeWorkerRegistryRegistration(path, fileWorkerRegistration{
		Name:          name,
		Type:          workerType,
		LastHeartbeat: at.UTC().Format(time.RFC3339),
	})
}

func writeWorkerRegistryRegistration(path string, registration fileWorkerRegistration) error {
	registration.Name = strings.TrimSpace(registration.Name)
	registration.Type = strings.TrimSpace(registration.Type)
	if registration.Name == "" {
		return fmt.Errorf("worker registry registration name is required")
	}
	if registration.Type == "" {
		registration.Type = "auto"
	}
	doc := fileWorkerRegistry{}
	if data, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(data))) > 0 {
		if err := json.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("parse existing worker registry: %w", err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	upserted := false
	workers := make([]fileWorkerRegistration, 0, len(doc.Workers)+1)
	for _, existing := range doc.Workers {
		if strings.TrimSpace(existing.Name) == "" {
			continue
		}
		if existing.Name == registration.Name {
			if !upserted {
				workers = append(workers, registration)
				upserted = true
			}
			continue
		}
		workers = append(workers, existing)
	}
	if !upserted {
		workers = append(workers, registration)
	}
	sort.Slice(workers, func(i, j int) bool {
		return workers[i].Name < workers[j].Name
	})
	doc.Workers = workers
	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
