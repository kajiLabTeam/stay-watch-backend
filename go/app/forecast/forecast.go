// Package forecast は、1 人分の入退室ログから日単位の予測（統合計画の層 1・層 2）を作る。
// DB に依存しない。計算は stay-watch-predict を使う。
package forecast

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/kajiLabTeam/stay-watch-predict/days"
	"github.com/kajiLabTeam/stay-watch-predict/gmm"
	"github.com/kajiLabTeam/stay-watch-predict/rate"
	"github.com/kajiLabTeam/stay-watch-predict/score"
)

// Points は 1 日を 10 分刻みにした点の数
const Points = 144

// Stay は 1 回の滞在（logs の start_at, end_at）。JST の時刻。
// 在室中の滞在は end_at が仮の値（2016-01-01）で、End が Start より前になる
type Stay struct {
	Start, End time.Time
}

// Open は在室中（まだ退室していない）滞在かどうか
func (s Stay) Open() bool { return s.End.Before(s.Start) }

// Options は予測の設定。初期値は DefaultOptions
type Options struct {
	Weighting days.Weighting
	Prior     rate.Prior
}

// Prior は在室の予測に使う事前分布 Beta(α, β)。stay-watch-predict v0.3.0 の共通の値
// （α = 0.5、β = 2。来る確率の見込みを 0.2 から始める）。人・活動・一時退室で同じ値を使う
var Prior = rate.DefaultPrior

// DefaultOptions は予測の設定。stay-watch-predict v0.3.0 の共通の値
// （新しさの重みの半減期 15 週、事前分布は Prior）。時刻の分布（GMM）の σ の下限は 45 分（gmm.MinStd）
var DefaultOptions = Options{
	Weighting: days.HalfLife{Weeks: days.DefaultHalfLifeWeeks},
	Prior:     Prior,
}

// Day は 1 人・1 曜日の予測
type Day struct {
	// Rate はその曜日に来る確率 r（層 1）
	Rate float64
	// Presence は 10 分刻み 144 点の在室確率 r·(F来訪 − F退室)
	Presence []float64
	// VisitCDF・DepartureCDF は、来る日に限った来訪・退室時刻の CDF（0〜1）。
	// その曜日に一度も来ていなければ nil
	VisitCDF, DepartureCDF []float64
	// RepresentativeVisit・RepresentativeDeparture は代表時刻（"HH:MM"）。データがなければ ""
	RepresentativeVisit, RepresentativeDeparture string

	person gmm.Person
}

// daily は 1 日分の最初の入室と最後の退室（分）、その日の退室済みの滞在。
// open は退室していない滞在がある日（最後の退室時刻が分からない）
type daily struct {
	visit, depart float64
	stays         []score.Stay
	open          bool
}

// groupByDay は滞在を入室日ごとにまとめる。日付をまたぐ滞在は、入室した日の 24:00 で打ち切る
func groupByDay(stays []Stay) map[time.Time]*daily {
	out := map[time.Time]*daily{}
	for _, s := range stays {
		d := days.Of(s.Start)
		start := gmm.Minutes(s.Start)
		x := out[d]
		if x == nil {
			x = &daily{visit: start, depart: -1}
			out[d] = x
		}
		x.visit = math.Min(x.visit, start)
		if s.Open() {
			x.open = true
			continue
		}
		end := 1440.0
		if days.Of(s.End).Equal(d) {
			end = math.Max(start, gmm.Minutes(s.End))
		}
		x.depart = math.Max(x.depart, end)
		x.stays = append(x.stays, score.Stay{Day: d, Start: start, End: end})
	}
	return out
}

// Predict は weekday の予測を作る。today とそれ以降のログは使わない
func Predict(stays []Stay, closed days.Set, today time.Time, weekday time.Weekday, opt Options) Day {
	byDay := groupByDay(stays)
	today = days.Of(today)
	var first time.Time
	for d := range byDay {
		if first.IsZero() || d.Before(first) {
			first = d
		}
	}
	res := Day{Presence: make([]float64, Points)}
	if first.IsZero() {
		res.Rate = rate.Rate(nil, opt.Prior)
		res.person = gmm.Person{R: res.Rate}
		return res
	}
	open := days.OnWeekday(days.Open(first, today, closed), weekday)
	occurred := days.Set{}
	var visits, departs []float64
	for _, d := range open {
		if x := byDay[d]; x != nil {
			occurred.Add(d)
			visits = append(visits, x.visit)
			if !x.open && x.depart >= 0 {
				departs = append(departs, x.depart)
			}
		}
	}
	res.Rate = rate.Rate(rate.Observe(open, occurred, today, opt.Weighting), opt.Prior)
	p := gmm.Person{R: res.Rate}
	p.Visit, _ = gmm.Fit(visits)
	p.Depart, _ = gmm.Fit(departs)
	res.person = p
	for i := range Points {
		res.Presence[i] = p.Present(float64(i * 10))
	}
	if p.Visit != nil {
		res.VisitCDF = curve(p.Visit)
		res.RepresentativeVisit = clock(p.Visit.Representative())
	}
	if p.Depart != nil {
		res.DepartureCDF = curve(p.Depart)
		res.RepresentativeDeparture = clock(p.Depart.Representative())
	}
	return res
}

// Remaining は、t（分）までに来ていないときに、これから来る確率
func (d Day) Remaining(t float64) float64 { return d.person.Remaining(t) }

// VisitBy は来訪時刻の確率。forward なら t（分）までに来る確率 r·F来訪(t)、
// そうでなければ t より後に来る確率 r·(1 − F来訪(t))。その曜日に来たことがなければ 0
func (d Day) VisitBy(t float64, forward bool) float64 {
	return byTime(d.person.R, d.person.Visit, t, forward)
}

// DepartBy は退室時刻の確率。forward なら t（分）までに帰る確率 r·F退室(t)、
// そうでなければ t より後に帰る確率 r·(1 − F退室(t))。退室のデータがなければ 0
func (d Day) DepartBy(t float64, forward bool) float64 {
	return byTime(d.person.R, d.person.Depart, t, forward)
}

func byTime(r float64, m *gmm.Model, t float64, forward bool) float64 {
	if m == nil {
		return 0
	}
	f := m.CDF(t)
	if !forward {
		f = 1 - f
	}
	return math.Min(1, math.Max(0, r*f))
}

// ReturnProbability は、今日 left（分）に退室して away 分たっても戻っていない人が、今日のうちに戻ってくる確率。
// 過去の退室（全曜日、today より前）から stay-watch-predict の score.ReturnModel で求める：
// 戻った退室の割合 p、戻った退室・帰った退室それぞれの時刻の分布、戻るまでの長さの分布を使う
func ReturnProbability(stays []Stay, today time.Time, left, away float64, opt Options) float64 {
	today = days.Of(today)
	var all []score.Stay
	for d, x := range groupByDay(stays) {
		if d.Before(today) {
			all = append(all, x.stays...)
		}
	}
	m := score.NewReturnModel(score.Exits(all), today, opt.Weighting, opt.Prior, gmm.MinStd)
	return m.P(left, away)
}

// Today は今日の入退室の状況
type Today struct {
	// Arrived は今日すでに入室したか
	Arrived bool
	// LeftAt は今日の最後の退室時刻（分）。今日来ていない、または在室中なら -1
	LeftAt float64
}

// TodayStatus は today の入退室の状況を返す
func TodayStatus(stays []Stay, today time.Time) Today {
	x := groupByDay(stays)[days.Of(today)]
	if x == nil {
		return Today{LeftAt: -1}
	}
	if x.open || len(x.stays) == 0 {
		return Today{Arrived: true, LeftAt: -1}
	}
	sort.Slice(x.stays, func(i, j int) bool { return x.stays[i].End < x.stays[j].End })
	return Today{Arrived: true, LeftAt: x.stays[len(x.stays)-1].End}
}

func curve(m *gmm.Model) []float64 {
	out := make([]float64, Points)
	for i := range out {
		out[i] = m.CDF(float64(i * 10))
	}
	return out
}

// clock は分を "HH:MM" にする（四捨五入、24 時間で折り返す）
func clock(m float64) string {
	t := (int(math.Round(m))%1440 + 1440) % 1440
	return fmt.Sprintf("%02d:%02d", t/60, t%60)
}

// Clock は分を "HH:MM" にする
func Clock(m float64) string { return clock(m) }

// MySQLWeekday は MySQL の WEEKDAY()（月=0〜日=6）を time.Weekday に変える
func MySQLWeekday(w int) time.Weekday { return time.Weekday((w + 1) % 7) }
