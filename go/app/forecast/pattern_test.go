package forecast

import (
	"testing"
	"time"

	"github.com/kajiLabTeam/stay-watch-predict/days"
)

func TestPatternDays(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	at := func(d, h, m int) time.Time { return time.Date(2026, 12, d, h, m, 0, 0, jst) }
	placeholder := time.Date(2016, 1, 1, 0, 0, 0, 0, jst)
	stays := []Stay{
		{at(1, 9, 0), at(1, 12, 0)},
		{at(1, 13, 0), at(1, 17, 30)}, // same day: visit 9:00, stay until 17:30
		{at(2, 10, 0), placeholder},   // still in the room: departure unknown
		{at(3, 11, 0), at(3, 12, 0)},  // closed day
		{at(7, 9, 0), at(7, 10, 0)},   // today: not used
	}
	got := PatternDays(stays, days.NewSet(days.Date(2026, 12, 3)), at(7, 12, 0), Options{Weighting: days.Uniform{}})
	if len(got) != 1 {
		t.Fatalf("days = %+v", got)
	}
	if d := got[0]; d.Visit != 540 || d.Stay != 510 || d.Weight != 1 {
		t.Errorf("day = %+v", d)
	}
	if PatternDays(nil, nil, at(7, 0, 0), DefaultOptions) != nil {
		t.Error("no stays, no days")
	}
}
