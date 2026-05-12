package transport

import (
	"math/rand/v2"
	"time"
)

// backoff computes the delay before retry attempt n (0-indexed). It applies
// exponential backoff bounded by max with up to 25% jitter.
func backoff(initial, max time.Duration, attempt int) time.Duration {
	d := initial << attempt
	if d <= 0 || d > max {
		d = max
	}
	jitter := time.Duration(rand.Int64N(int64(d) / 4))
	return d + jitter
}
