// Package calendar は日付の扱い（閉室日・開室日）の、DB に依存しない部分。
package calendar

import (
	"fmt"
	"time"
)

// DateLayout は閉室日・開室日の API で使う日付の形式
const DateLayout = "2006-01-02"

// MaxOpenDaysRange は開室日の一覧で一度に指定できる最大の日数
const MaxOpenDaysRange = 3 * 366

// JST は日付を数えるタイムゾーン
var JST = time.FixedZone("Asia/Tokyo", 9*60*60)

// ParseDate は "2006-01-02" を JST の 0 時として解釈する
func ParseDate(s string) (time.Time, error) {
	return time.ParseInLocation(DateLayout, s, JST)
}

// Today は JST での今日の 0 時
func Today() time.Time {
	y, m, d := time.Now().In(JST).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, JST)
}

// ValidateDateRange は from <= to かつ範囲が MaxOpenDaysRange 日以内かを確かめる
func ValidateDateRange(from, to time.Time) error {
	if to.Before(from) {
		return fmt.Errorf("from must not be after to")
	}
	if to.Sub(from).Hours()/24 >= MaxOpenDaysRange {
		return fmt.Errorf("range must be within %d days", MaxOpenDaysRange)
	}
	return nil
}

// OpenDaysBetween は [from, to] のうち closed（"2006-01-02" の集合）にない日を返す
func OpenDaysBetween(from, to time.Time, closed map[string]bool) []string {
	open := []string{}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		s := d.Format(DateLayout)
		if !closed[s] {
			open = append(open, s)
		}
	}
	return open
}

// NextAt は now より後の、最初の hour:00（JST）
func NextAt(now time.Time, hour int) time.Time {
	now = now.In(JST)
	next := time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, JST)
	if !next.After(now) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}
