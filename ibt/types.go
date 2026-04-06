// Package ibt reads iRacing .ibt telemetry files.
package ibt

import "time"

// SubHeader follows the main irsdk.Header in an .ibt file and contains
// session-level metadata recorded by the telemetry logger.
type SubHeader struct {
	SessionStartDate   int64
	SessionStartTime   float64
	SessionEndTime     float64
	SessionLapCount    int32
	SessionRecordCount int32
}

// StartTime converts the Windows FILETIME stored in SessionStartDate to
// a Go time.Time in UTC.
//
// A Windows FILETIME is the number of 100-nanosecond intervals since
// 1601-01-01T00:00:00Z. The constant below is the number of such
// intervals between the Windows epoch and the Unix epoch (1970-01-01).
func (s SubHeader) StartTime() time.Time {
	const windowsEpochDiff = 116444736000000000
	unixNano := (s.SessionStartDate - windowsEpochDiff) * 100
	return time.Unix(0, unixNano)
}
