// Package kit: the Kit every use case shares, as internal/platform/kit declares it.
package kit

import "time"

// Kit holds the clock and the logger.
type Kit struct {
	Now func() time.Time
	Log func(msg string)
}
