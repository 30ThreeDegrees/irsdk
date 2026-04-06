package irsdk

import "time"

type config struct {
	dataTimeout time.Duration
	maxFPS      int
}

func defaultConfig() config {
	return config{
		dataTimeout: 32 * time.Millisecond,
	}
}

// Option configures a Connection.
type Option func(*config)

// WithDataTimeout sets the WaitForSingleObject timeout when waiting for
// new telemetry data. Default is 32ms.
func WithDataTimeout(d time.Duration) Option {
	return func(c *config) {
		c.dataTimeout = d
	}
}

// WithMaxFPS throttles the telemetry read rate. Default is 0 (unlimited).
func WithMaxFPS(fps int) Option {
	return func(c *config) {
		c.maxFPS = fps
	}
}
