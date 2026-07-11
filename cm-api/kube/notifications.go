package kube

import (
	"cm-api/models"
	"cm-api/notification"
	"context"
)

func (c *CmClient) recordServiceEvent(ctx context.Context, event *models.ServiceStatusEvent) error {
	if err := c.ServiceEventRepo.Create(ctx, event); err != nil {
		return err
	}

	go func(eventCopy models.ServiceStatusEvent) {
		if err := notification.NewService(c.DB).DispatchServiceEvent(context.Background(), eventCopy); err != nil {
			logger.Error("failed to dispatch service notification", "serviceId", eventCopy.ServiceID, "type", eventCopy.Type, "error", err.Error())
		}
	}(*event)

	return nil
}
