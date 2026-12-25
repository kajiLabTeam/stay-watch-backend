package service

import (
	"fmt"
	"log"

	"Stay_watch/calendar"
	"Stay_watch/forecast"
	"Stay_watch/model"
)

type PredictionService struct{}

// GetPrediction は各ユーザの、曜日 weekday（MySQL の WEEKDAY、月=0）の来訪（"visit"）または
// 退室（"departure"）の代表時刻（"HH:MM"）を返す。
//
// 代表時刻は、統合計画の予測（層 2）の GMM で最も重い成分の中心。
// その曜日に来たことがない人、ログを取得できなかった人は ""
func (PredictionService) GetPrediction(action string, userIDs []int64, weekday int) (model.PredictionResponse, error) {
	if action != "visit" && action != "departure" {
		return model.PredictionResponse{}, fmt.Errorf("invalid action: %s", action)
	}
	today := calendar.Today()
	closed, err := closedSet(today)
	if err != nil {
		return model.PredictionResponse{}, err
	}
	res := model.PredictionResponse{Weekday: weekday, Result: []model.PredictionResult{}}
	for _, id := range userIDs {
		stays, err := userStays(id)
		if err != nil {
			log.Printf("prediction time: user %d: %v", id, err)
			res.Result = append(res.Result, model.PredictionResult{UserID: id, PredictionTime: ""})
			continue
		}
		d := forecast.Predict(stays, closed, today, forecast.MySQLWeekday(weekday), forecast.DefaultOptions)
		t := d.RepresentativeVisit
		if action == "departure" {
			t = d.RepresentativeDeparture
		}
		res.Result = append(res.Result, model.PredictionResult{UserID: id, PredictionTime: t})
	}
	return res, nil
}
