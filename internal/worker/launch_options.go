package worker

import "github.com/zhibibeibai-coder/agent-hub/config"

func WorkerLaunchControllerOptions(settings config.WorkerLaunchSettings, events func(WorkerLaunchEvent)) []WorkerLaunchControllerOption {
	var opts []WorkerLaunchControllerOption
	if events != nil {
		opts = append(opts, WithWorkerLaunchEvents(events))
	}
	if settings.StatusPath != "" {
		opts = append(opts, WithWorkerLaunchStatus(settings.StatusPath))
	}
	return opts
}
