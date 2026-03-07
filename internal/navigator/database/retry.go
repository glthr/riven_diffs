package database

import (
	"strings"
	"time"
)

func retryDBOperation(operation func() error, maxRetries int) error {
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		err := operation()
		if err == nil {
			return nil
		}

		if strings.Contains(err.Error(), "database is locked") ||
			strings.Contains(err.Error(), "SQLITE_BUSY") {
			lastErr = err
			waitTime := time.Duration(10*(1<<uint(i))) * time.Millisecond
			if waitTime > 200*time.Millisecond {
				waitTime = 200 * time.Millisecond
			}
			time.Sleep(waitTime)
			continue
		}

		return err
	}
	return lastErr
}
