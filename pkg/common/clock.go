package common

import "time"

var IST = time.FixedZone("IST", 5*60*60+30*60)

func StartOfToday() time.Time {
	now := time.Now().In(IST)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, IST)
}
