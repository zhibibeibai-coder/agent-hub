package worker

import "context"

func (c *WorkerLaunchController) loadStatus() error {
	processed, err := c.status.Load(context.Background())
	if err != nil {
		return err
	}
	for id := range processed {
		c.processed[id] = struct{}{}
	}
	return nil
}

func (c *WorkerLaunchController) markLaunchAttempt(ctx context.Context, req WorkerLaunchRequest) error {
	return c.status.RecordLaunchAttempt(ctx, req, launchWorkerName(req))
}

func (c *WorkerLaunchController) markLaunchSucceeded(ctx context.Context, req WorkerLaunchRequest) error {
	return c.status.RecordLaunchSuccess(ctx, req, launchWorkerName(req))
}

func (c *WorkerLaunchController) markLaunchFailed(ctx context.Context, req WorkerLaunchRequest, cause error) error {
	return c.status.RecordLaunchFailure(ctx, req, launchWorkerName(req), cause)
}

func (c *WorkerLaunchController) markProcessed(ctx context.Context, req WorkerLaunchRequest) error {
	c.processed[req.ID] = struct{}{}
	return c.status.MarkProcessed(ctx, req.ID)
}
