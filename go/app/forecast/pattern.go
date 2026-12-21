package forecast

import (
	"time"

	"github.com/kajiLabTeam/stay-watch-predict/days"
	"github.com/kajiLabTeam/stay-watch-predict/pattern"
)

// PatternDays は層 3（日のパターン）に使う日の列を作る。today より前の開室日のうち、
// 来て退室まで分かっている日を、すべての曜日について (来訪時刻, 滞在時間) にする。
// 重みは opt.Weighting（新しさの重み）
func PatternDays(stays []Stay, closed days.Set, today time.Time, opt Options) []pattern.Day {
	byDay := groupByDay(stays)
	today = days.Of(today)
	var first time.Time
	for d := range byDay {
		if first.IsZero() || d.Before(first) {
			first = d
		}
	}
	if first.IsZero() {
		return nil
	}
	var out []pattern.Day
	for _, d := range days.Open(first, today, closed) {
		x := byDay[d]
		if x == nil || x.open || x.depart < 0 {
			continue
		}
		out = append(out, pattern.Day{Date: d, Visit: x.visit, Stay: x.depart - x.visit, Weight: opt.Weighting.Weight(d, today)})
	}
	return out
}
