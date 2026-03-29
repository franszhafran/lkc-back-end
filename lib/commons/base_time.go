package commons

import "time"

const (
	TimeSecondFormat   = "2006-01-02T15:04:05Z"
	TimeMilliFormat    = "2006-01-02T15:04:05.999Z"
	TimeMicroFormat    = "2006-01-02T15:04:05.999999Z"
	TimeNanoFormat     = "2006-01-02T15:04:05.999999999Z"
	TimeTimezoneFormat = "2006-01-02T15:04:05+07:00"
	DateFormat         = "2006-01-02"
	DayDuration        = 24 * time.Hour
)

var (
	TimeLocation = time.FixedZone("UTC+7", 7*60*60)
)
