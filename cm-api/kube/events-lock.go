package kube

import (
	"cm-api/models"
	"context"
	"fmt"
	"time"
)

func (cm *CmClient) AcquireLock(
	ctx context.Context,
	lockName string,
	owner string,
) error {

	ttl := 30 * time.Second
	pollInterval := 200 * time.Millisecond
	waitTimeout := 10 * time.Second

	deadline := time.Now().Add(waitTimeout)

	for {
		now := time.Now()

		lock := models.DBLock{
			Name:      lockName,
			Owner:     owner,
			LockedAt:  now,
			ExpiresAt: now.Add(ttl),
		}

		// Try fast path: insert
		err := cm.DB.WithContext(ctx).Create(&lock).Error
		if err == nil {
			return nil // 🎉 lock acquired
		}

		// Try stealing expired lock
		res := cm.DB.WithContext(ctx).
			Model(&models.DBLock{}).
			Where("name = ? AND expires_at < ?", lockName, now).
			Updates(map[string]interface{}{
				"owner":      owner,
				"locked_at":  now,
				"expires_at": now.Add(ttl),
			})

		if res.Error == nil && res.RowsAffected == 1 {
			return nil // 🔓 stolen expired lock
		}

		// Timeout?
		if time.Now().After(deadline) {
			return fmt.Errorf("timeout waiting for lock: %s", lockName)
		}

		// Poll
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pollInterval):
		}
	}
}

func (cm *CmClient) ReleaseLock(ctx context.Context, lockName string, owner string) error {
	return cm.DB.WithContext(ctx).
		Where("name = ? AND owner = ?", lockName, owner).
		Delete(&models.DBLock{}).
		Error
}
