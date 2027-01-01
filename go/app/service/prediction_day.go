package service

import (
	"time"

	"Stay_watch/calendar"
	"Stay_watch/forecast"
	"Stay_watch/model"

	"github.com/kajiLabTeam/stay-watch-predict/days"
)

// 統合計画の予測（層 1・層 2）を DB のログから作るサービス
type PredictionDayService struct{}

// userStays はユーザの全滞在を取得する
func userStays(userID int64) ([]forecast.Stay, error) {
	db := connect()
	closer, err := db.DB()
	if err != nil {
		return nil, err
	}
	defer closer.Close()
	var logs []model.Log
	if err := db.Select("start_at, end_at").Where("user_id = ?", userID).Find(&logs).Error; err != nil {
		return nil, err
	}
	stays := make([]forecast.Stay, len(logs))
	for i, l := range logs {
		stays[i] = forecast.Stay{Start: l.StartAt.In(calendar.JST), End: l.EndAt.In(calendar.JST)}
	}
	return stays, nil
}

// closedSet は今日までの閉室日の集合
func closedSet(today time.Time) (days.Set, error) {
	from := time.Date(2000, 1, 1, 0, 0, 0, 0, calendar.JST)
	list, err := ClosedDayService{}.List(from, today)
	if err != nil {
		return nil, err
	}
	set := days.Set{}
	for _, d := range list {
		set.Add(d.Date.In(calendar.JST))
	}
	return set, nil
}

// GetDay は各ユーザの、曜日 weekday（MySQL の WEEKDAY、月=0）の予測を返す
func (PredictionDayService) GetDay(userIDs []int64, weekday int) (model.PredictionDayResponse, error) {
	today := calendar.Today()
	closed, err := closedSet(today)
	if err != nil {
		return model.PredictionDayResponse{}, err
	}
	res := model.PredictionDayResponse{Weekday: weekday, Result: []model.PredictionDayResult{}}
	for _, id := range userIDs {
		stays, err := userStays(id)
		if err != nil {
			return res, err
		}
		d := forecast.Predict(stays, closed, today, forecast.MySQLWeekday(weekday), forecast.DefaultOptions)
		res.Result = append(res.Result, model.PredictionDayResult{
			UserID:                  id,
			Rate:                    d.Rate,
			Presence:                d.Presence,
			VisitCDF:                d.VisitCDF,
			DepartureCDF:            d.DepartureCDF,
			RepresentativeVisit:     d.RepresentativeVisit,
			RepresentativeDeparture: d.RepresentativeDeparture,
		})
	}
	return res, nil
}

// GetRemainingVisit は今日の時刻 minutes（分）での、各ユーザの「これから来る確率」と今日の状況を返す
func (PredictionDayService) GetRemainingVisit(userIDs []int64, minutes float64) (model.RemainingVisitResponse, error) {
	today := calendar.Today()
	closed, err := closedSet(today)
	if err != nil {
		return model.RemainingVisitResponse{}, err
	}
	weekday := (int(today.Weekday()) + 6) % 7
	res := model.RemainingVisitResponse{Time: forecast.Clock(minutes), Weekday: weekday, Result: []model.RemainingVisitResult{}}
	room := RoomService{}
	for _, id := range userIDs {
		stays, err := userStays(id)
		if err != nil {
			return res, err
		}
		err, inRoom := room.GetStayer(id)
		if err != nil {
			return res, err
		}
		st := forecast.TodayStatus(stays, today)
		r := model.RemainingVisitResult{
			UserID:  id,
			Arrived: st.Arrived || inRoom,
			InRoom:  inRoom,
		}
		if r.Arrived && !inRoom && st.LeftAt >= 0 {
			left := forecast.Clock(st.LeftAt)
			r.LeftAt = &left
			p := forecast.ReturnProbability(stays, today, st.LeftAt, minutes-st.LeftAt, forecast.DefaultOptions)
			r.ReturnProbability = &p
		}
		if !r.Arrived {
			p := forecast.Predict(stays, closed, today, today.Weekday(), forecast.DefaultOptions).Remaining(minutes)
			r.Probability = &p
		}
		res.Result = append(res.Result, r)
	}
	return res, nil
}
