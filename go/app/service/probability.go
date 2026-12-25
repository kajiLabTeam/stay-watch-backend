package service

import (
	"fmt"
	"log"
	"time"

	"Stay_watch/calendar"
	"Stay_watch/forecast"
	"Stay_watch/model"
)

type ProbabilityService struct{}

// GetProbability は各ユーザの、曜日 weekday（MySQL の WEEKDAY、月=0）の来訪・退室時刻の確率を返す。
// action が "visit" なら来訪、"departure" なら退室。isForward なら時刻 hhmm までに、
// そうでなければ hhmm より後に、その曜日に来訪（退室）する確率。
//
// 統合計画の予測（層 1 × 層 2）で計算する：その曜日に来る確率 r × 来る日に限った時刻の CDF。
// その曜日に来たことがない人、ログを取得できなかった人は 0
func (ProbabilityService) GetProbability(action string, userIDs []int64, weekday int, hhmm string, isForward bool) (model.ProbabilityResponse, error) {
	if action != "visit" && action != "departure" {
		return model.ProbabilityResponse{}, fmt.Errorf("invalid action: %s", action)
	}
	t, err := clockMinutes(hhmm)
	if err != nil {
		return model.ProbabilityResponse{}, err
	}
	today := calendar.Today()
	closed, err := closedSet(today)
	if err != nil {
		return model.ProbabilityResponse{}, err
	}
	res := model.ProbabilityResponse{Weekday: weekday, Time: hhmm, IsForward: isForward, Result: []model.ProbabilityResult{}}
	for _, id := range userIDs {
		stays, err := userStays(id)
		if err != nil {
			log.Printf("prediction probability: user %d: %v", id, err)
			res.Result = append(res.Result, model.ProbabilityResult{UserID: id, Probability: 0})
			continue
		}
		d := forecast.Predict(stays, closed, today, forecast.MySQLWeekday(weekday), forecast.DefaultOptions)
		p := d.VisitBy(t, isForward)
		if action == "departure" {
			p = d.DepartBy(t, isForward)
		}
		res.Result = append(res.Result, model.ProbabilityResult{UserID: id, Probability: p})
	}
	return res, nil
}

// clockMinutes は "HH:MM" を 0:00 からの分にする
func clockMinutes(hhmm string) (float64, error) {
	t, err := time.Parse("15:04", hhmm)
	if err != nil {
		return 0, fmt.Errorf("time must be HH:MM: %w", err)
	}
	return float64(t.Hour()*60 + t.Minute()), nil
}
