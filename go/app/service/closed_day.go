package service

import (
	"errors"
	"time"

	"Stay_watch/calendar"
	"Stay_watch/model"

	"gorm.io/gorm"
)

// ErrClosedDayExists は同じ日付の閉室日がすでにあるときに返す
var ErrClosedDayExists = errors.New("closed day already exists")

// ErrClosedDayNotFound は削除する閉室日がないときに返す
var ErrClosedDayNotFound = errors.New("closed day not found")

type ClosedDayService struct{}

// 期間 [from, to] の閉室日を日付順に取得する
func (ClosedDayService) List(from, to time.Time) ([]model.ClosedDay, error) {
	db := connect()
	closer, err := db.DB()
	if err != nil {
		return nil, err
	}
	defer closer.Close()
	var days []model.ClosedDay
	result := db.Where("date BETWEEN ? AND ?", from.Format(calendar.DateLayout), to.Format(calendar.DateLayout)).Order("date").Find(&days)
	return days, result.Error
}

// 閉室日を登録する。同じ日付がすでにあれば ErrClosedDayExists を返す
func (ClosedDayService) Create(date time.Time, reason string) error {
	db := connect()
	closer, err := db.DB()
	if err != nil {
		return err
	}
	defer closer.Close()
	var count int64
	if err := db.Model(&model.ClosedDay{}).Where("date = ?", date.Format(calendar.DateLayout)).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ErrClosedDayExists
	}
	return db.Create(&model.ClosedDay{Date: date, Reason: reason}).Error
}

// 閉室日を削除する。登録がなければ ErrClosedDayNotFound を返す
func (ClosedDayService) Delete(date time.Time) error {
	db := connect()
	closer, err := db.DB()
	if err != nil {
		return err
	}
	defer closer.Close()
	result := db.Where("date = ?", date.Format(calendar.DateLayout)).Delete(&model.ClosedDay{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrClosedDayNotFound
	}
	return nil
}

// 期間 [from, to] の開室日（閉室日として登録されていない日）を返す
func (s ClosedDayService) OpenDays(from, to time.Time) ([]string, error) {
	if err := calendar.ValidateDateRange(from, to); err != nil {
		return nil, err
	}
	closed, err := s.List(from, to)
	if err != nil {
		return nil, err
	}
	set := make(map[string]bool, len(closed))
	for _, d := range closed {
		set[d.Date.Format(calendar.DateLayout)] = true
	}
	return calendar.OpenDaysBetween(from, to, set), nil
}

// IsNotFound はレコードがないエラーかどうか
func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, ErrClosedDayNotFound)
}
