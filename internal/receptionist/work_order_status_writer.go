package receptionist

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

func WriteWorkOrderStatusFileWithRuntimeObservationSet(path string, snapshot WorkOrderSnapshot, now time.Time, observations WorkOrderRuntimeObservations) error {
	status := BuildWorkOrderStatusWithRuntimeObservationSet(snapshot, now, observations)
	data, err := json.MarshalIndent(status, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
