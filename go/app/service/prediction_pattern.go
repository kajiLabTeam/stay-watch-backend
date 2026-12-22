package service

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"sort"
	"time"

	"Stay_watch/calendar"
	"Stay_watch/forecast"
	"Stay_watch/model"

	"github.com/kajiLabTeam/stay-watch-predict/pattern"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DefaultPatternLambda は曜日ごとの型の割合を全体の割合に寄せる強さ（仮の日数）の既定値。
// 値は検証で決める
const DefaultPatternLambda = 5.0

// patternBatchHour は夜間の当てはめを始める時刻（JST）
const patternBatchHour = 4

// 層 3（日のパターン、試作）の当てはめと読み出し
type PredictionPatternService struct{}

// FitAll は全ユーザの日の型を当てはめ、user_patterns に保存する。来た日のないユーザは飛ばす
func (PredictionPatternService) FitAll() (int, error) {
	db := connect()
	closer, err := db.DB()
	if err != nil {
		return 0, err
	}
	defer closer.Close()

	var userIDs []int64
	if err := db.Model(&model.User{}).Pluck("id", &userIDs).Error; err != nil {
		return 0, err
	}
	today := calendar.Today()
	closed, err := closedSet(today)
	if err != nil {
		return 0, err
	}
	fitted := 0
	for _, id := range userIDs {
		stays, err := userStays(id)
		if err != nil {
			return fitted, err
		}
		ds := forecast.PatternDays(stays, closed, today, forecast.DefaultOptions)
		p, err := pattern.Fit(ds)
		if errors.Is(err, pattern.ErrNoData) {
			continue
		}
		if err != nil {
			return fitted, err
		}
		b, err := json.Marshal(p)
		if err != nil {
			return fitted, err
		}
		row := model.UserPattern{UserID: id, Days: len(ds), FittedAt: time.Now(), Model: string(b)}
		if err := db.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"updated_at", "days", "fitted_at", "model"}),
		}).Create(&row).Error; err != nil {
			return fitted, err
		}
		fitted++
	}
	return fitted, nil
}

// StartPatternBatch は日の型の当てはめを、起動時（一度も当てはめていないか、最後から 24 時間以上たっていれば）と
// 毎日 patternBatchHour 時に行う。PATTERN_BATCH_DISABLED=1 なら何もしない
func StartPatternBatch() {
	if os.Getenv("PATTERN_BATCH_DISABLED") == "1" {
		log.Println("pattern batch: disabled")
		return
	}
	go func() {
		if patternStale() {
			runPatternBatch()
		}
		for {
			time.Sleep(time.Until(calendar.NextAt(time.Now(), patternBatchHour)))
			runPatternBatch()
		}
	}()
}

func runPatternBatch() {
	start := time.Now()
	n, err := PredictionPatternService{}.FitAll()
	if err != nil {
		log.Printf("pattern batch: %v (fitted %d users)", err, n)
		return
	}
	log.Printf("pattern batch: fitted %d users in %s", n, time.Since(start).Round(time.Millisecond))
}

func patternStale() bool {
	db := connect()
	closer, err := db.DB()
	if err != nil {
		return true
	}
	defer closer.Close()
	var last model.UserPattern
	if err := db.Order("fitted_at DESC").First(&last).Error; err != nil {
		return true
	}
	return time.Since(last.FittedAt) >= 24*time.Hour
}

// Get は各ユーザの、曜日 weekday（MySQL の WEEKDAY、月=0）の日の型と在室確率を返す。
// r は層 1 をその場で計算し、型は保存済みの当てはめを使う
func (PredictionPatternService) Get(userIDs []int64, weekday int, lambda float64) (model.PredictionPatternResponse, error) {
	res := model.PredictionPatternResponse{Weekday: weekday, Lambda: lambda, Result: []model.PredictionPatternResult{}}
	today := calendar.Today()
	closed, err := closedSet(today)
	if err != nil {
		return res, err
	}
	db := connect()
	closer, err := db.DB()
	if err != nil {
		return res, err
	}
	defer closer.Close()

	w := forecast.MySQLWeekday(weekday)
	for _, id := range userIDs {
		stays, err := userStays(id)
		if err != nil {
			return res, err
		}
		r := model.PredictionPatternResult{
			UserID:   id,
			Rate:     forecast.Predict(stays, closed, today, w, forecast.DefaultOptions).Rate,
			Patterns: []model.PatternSummary{},
		}
		var row model.UserPattern
		err = db.Where("user_id = ?", id).First(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			res.Result = append(res.Result, r)
			continue
		}
		if err != nil {
			return res, err
		}
		var p pattern.Pattern
		if err := json.Unmarshal([]byte(row.Model), &p); err != nil {
			return res, err
		}
		fitted := row.FittedAt.In(calendar.JST).Format(time.RFC3339)
		r.FittedAt, r.Days = &fitted, row.Days
		share := p.Smooth(w, lambda)
		for k, c := range p.Components {
			r.Patterns = append(r.Patterns, model.PatternSummary{
				Visit:       forecast.Clock(c.Mean[0]),
				StayMinutes: c.Mean[1],
				Share:       share[k],
				Overall:     p.Overall[k],
			})
		}
		sort.SliceStable(r.Patterns, func(a, b int) bool { return r.Patterns[a].Share > r.Patterns[b].Share })
		presence := p.Presence(w, lambda, r.Rate)
		r.Presence = presence[:]
		res.Result = append(res.Result, r)
	}
	return res, nil
}
