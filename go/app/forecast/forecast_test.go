package forecast

import (
	"math"
	"testing"
	"time"

	"github.com/kajiLabTeam/stay-watch-predict/days"
)

var jst = time.FixedZone("JST", 9*60*60)

func at(d time.Time, h, m int) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), h, m, 0, 0, jst)
}

// Mondays 10:00–12:00 and 12:30–18:00 for ten weeks; today is the
// eleventh Monday and has a stay that must not be used.
func mondays() ([]Stay, time.Time) {
	first := days.Date(2026, 10, 5)
	var stays []Stay
	for w := range 10 {
		d := first.AddDate(0, 0, 7*w)
		stays = append(stays, Stay{at(d, 10, 0), at(d, 12, 0)}, Stay{at(d, 12, 30), at(d, 18, 0)})
	}
	today := first.AddDate(0, 0, 70)
	stays = append(stays, Stay{at(today, 7, 0), at(today, 8, 0)})
	return stays, today
}

func TestPredictRegularMonday(t *testing.T) {
	stays, today := mondays()
	d := Predict(stays, nil, today, time.Monday, DefaultOptions)
	// 10 週すべて来ている。重み（半減期 15 週）の合計 W ≈ 8.0 で、r = (W + 0.5) / (W + 2.5) ≈ 0.81
	if d.Rate < 0.78 || d.Rate >= 1 {
		t.Fatalf("rate = %v", d.Rate)
	}
	if d.RepresentativeVisit != "10:00" || d.RepresentativeDeparture != "18:00" {
		t.Errorf("representative = %s / %s (today's 07:00 must not leak)", d.RepresentativeVisit, d.RepresentativeDeparture)
	}
	if len(d.Presence) != Points || d.Presence[14*6] < 0.75 || d.Presence[21*6] > 0.01 {
		t.Errorf("presence at 14:00 = %v, 21:00 = %v", d.Presence[14*6], d.Presence[21*6])
	}
	if d.VisitCDF[0] > 1e-6 || d.VisitCDF[Points-1] < 1-1e-6 {
		t.Error("visit CDF should rise from 0 to 1")
	}
}

func TestPredictOtherWeekdayHasNoCurves(t *testing.T) {
	stays, today := mondays()
	d := Predict(stays, nil, today, time.Tuesday, DefaultOptions)
	if d.VisitCDF != nil || d.RepresentativeVisit != "" {
		t.Error("never came on Tuesday: no curves")
	}
	if d.Rate > 0.2 {
		t.Errorf("Tuesday rate = %v", d.Rate)
	}
	for _, p := range d.Presence {
		if p != 0 {
			t.Fatal("presence should be all 0")
		}
	}
	if d.Remaining(600) != d.Rate {
		t.Error("remaining without data is r")
	}
}

func TestClosedDaysLeaveTheDenominator(t *testing.T) {
	stays, today := mondays()
	// Drop two Mondays of stays and mark them closed: the rate must not fall.
	var kept []Stay
	closed := days.Set{}
	for _, s := range stays {
		d := days.Of(s.Start)
		if d.Equal(days.Date(2026, 10, 12)) || d.Equal(days.Date(2026, 10, 19)) {
			closed.Add(d)
			continue
		}
		kept = append(kept, s)
	}
	withClosed := Predict(kept, closed, today, time.Monday, DefaultOptions)
	without := Predict(kept, nil, today, time.Monday, DefaultOptions)
	if withClosed.Rate <= without.Rate {
		t.Errorf("closed days should not count as absences: %v <= %v", withClosed.Rate, without.Rate)
	}
}

func TestNoData(t *testing.T) {
	d := Predict(nil, nil, days.Date(2026, 12, 22), time.Monday, DefaultOptions)
	// データがなければ事前分布の平均 α / (α + β) = 0.2
	if math.Abs(d.Rate-0.2) > 1e-12 || len(d.Presence) != Points {
		t.Fatalf("got %+v", d)
	}
}

func TestReturnProbabilityAndToday(t *testing.T) {
	stays, today := mondays()
	// 毎週 12:00 に出て 30 分で戻り、18:00 に帰る。
	// 12:00 に出て 10 分なら戻る見込みが高く、18:00 に出たら低い。12:00 に出て 3 時間戻らなければ低い
	lunch := ReturnProbability(stays, today, 720, 10, DefaultOptions)
	home := ReturnProbability(stays, today, 1080, 10, DefaultOptions)
	long := ReturnProbability(stays, today, 720, 180, DefaultOptions)
	if lunch < 0.5 || home > 0.2 || long > 0.2 {
		t.Errorf("return: lunch %v, home %v, long absence %v", lunch, home, long)
	}
	st := TodayStatus(stays, today)
	if !st.Arrived || st.LeftAt != 480 {
		t.Errorf("today = %+v", st)
	}
	if st := TodayStatus(stays, today.AddDate(0, 0, 1)); st.Arrived || st.LeftAt != -1 {
		t.Errorf("tomorrow = %+v", st)
	}
}

func TestOvernightStayIsCutAtMidnight(t *testing.T) {
	d := days.Date(2026, 12, 1)
	byDay := groupByDay([]Stay{{at(d, 22, 0), at(d.AddDate(0, 0, 1), 2, 0)}})
	if x := byDay[d]; x == nil || x.depart != 1440 {
		t.Fatalf("got %+v", x)
	}
	if byDay[d.AddDate(0, 0, 1)] != nil {
		t.Error("the next day must not count as a visit")
	}
}

func TestMySQLWeekday(t *testing.T) {
	if MySQLWeekday(0) != time.Monday || MySQLWeekday(6) != time.Sunday {
		t.Error("MySQL WEEKDAY: Monday = 0, Sunday = 6")
	}
}

func TestOpenStay(t *testing.T) {
	stays, today := mondays()
	placeholder := time.Date(2016, 1, 1, 0, 0, 0, 0, jst)
	// Still in the room now, and an unclosed stay in the past.
	stays = append(stays, Stay{at(today, 9, 0), placeholder}, Stay{at(days.Date(2026, 10, 5), 19, 0), placeholder})
	if st := TodayStatus(stays, today); !st.Arrived || st.LeftAt != -1 {
		t.Errorf("in the room: %+v", st)
	}
	d := Predict(stays, nil, today, time.Monday, DefaultOptions)
	if d.RepresentativeDeparture != "18:00" {
		t.Errorf("an unclosed stay must not count as leaving: %s", d.RepresentativeDeparture)
	}
}

func TestVisitByAndDepartBy(t *testing.T) {
	stays, today := mondays()
	d := Predict(stays, nil, today, time.Monday, DefaultOptions)
	// 毎週 10:00 来訪、18:00 退室
	if p := d.VisitBy(12*60, true); math.Abs(p-d.Rate) > 0.01 {
		t.Errorf("visit by 12:00 = %v, want r = %v", p, d.Rate)
	}
	if p := d.VisitBy(8*60, true); p > 0.01 {
		t.Errorf("visit by 8:00 = %v", p)
	}
	if p := d.VisitBy(8*60, false); math.Abs(p-d.Rate) > 0.01 {
		t.Errorf("visit after 8:00 = %v, want r", p)
	}
	if a, b := d.DepartBy(17*60, true), d.DepartBy(17*60, false); math.Abs(a+b-d.Rate) > 1e-9 {
		t.Errorf("by + after = %v, want r = %v", a+b, d.Rate)
	}
	if p := d.DepartBy(20*60, true); math.Abs(p-d.Rate) > 0.01 {
		t.Errorf("departed by 20:00 = %v", p)
	}
	tue := Predict(stays, nil, today, time.Tuesday, DefaultOptions)
	if tue.VisitBy(12*60, true) != 0 || tue.VisitBy(12*60, false) != 0 || tue.DepartBy(12*60, false) != 0 {
		t.Error("never came on Tuesday: 0")
	}
}
