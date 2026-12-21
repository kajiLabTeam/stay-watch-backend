package model

import (
	"time"

	"gorm.io/gorm"
)

// DBで user_name ならここでは UserName こうしてDBの値を取得している

type User struct {
	gorm.Model

	UUID        string
	Name        string
	Email       string
	Role        int64
	BeaconId    int64
	CommunityId int64
	PrivateKey  string
}

type DeletedUser struct {
	gorm.Model

	UUID        string
	Name        string
	Email       string
	Role        int64
	BeaconId    int64
	CommunityId int64
	UserId      int64
}

type Log struct {
	gorm.Model
	RoomID  int64
	StartAt time.Time
	EndAt   time.Time
	UserID  int64
	Rssi    int64
}

type Room struct {
	gorm.Model
	Name        string
	BuildingID  int64
	CommunityID int64
	Polygon     string
	RecieverID  string
}

type Building struct {
	gorm.Model
	Name    string
	MapFile string
}

type Stayer struct {
	gorm.Model
	UserID int64
	RoomID int64
	Rssi   int64
}

type Tag struct {
	gorm.Model
	Name        string
	CommunityId int64
}

type TagMap struct {
	gorm.Model
	UserID int64
	TagID  int64
}

type Attendance struct {
	gorm.Model
	UserID int64
	Date   string
	Flag   bool
}

type AttendanceTmp struct {
	UserID int64 `json:"userID" xorm:"user_id"`
	Flag   int64 `json:"exit" xorm:"flag"`
}

type Beacon struct {
	gorm.Model
	Type         string
	UuidEditable bool
}

type Community struct {
	gorm.Model
	Name string
}

// ClosedDay は研究室が閉まっていた日（年末年始・入試期間・停電など）。
// 予測の分母（開室日）から除く。手動で登録し、自動判定はしない。
type ClosedDay struct {
	ID        uint      `gorm:"primarykey" json:"-"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
	Date      time.Time `gorm:"type:date;uniqueIndex;not null" json:"-"`
	Reason    string    `gorm:"type:varchar(255)" json:"-"`
}

// UserPattern は層 3（日のパターン、試作）の当てはめ結果。ユーザごとに 1 行で、夜間の処理が上書きする。
// Model は stay-watch-predict の pattern.Pattern を JSON にしたもの
type UserPattern struct {
	ID        uint      `gorm:"primarykey" json:"-"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
	UserID    int64     `gorm:"uniqueIndex;not null" json:"-"`
	// Days は当てはめに使った日数
	Days     int       `gorm:"not null" json:"-"`
	FittedAt time.Time `gorm:"not null" json:"-"`
	Model    string    `gorm:"type:mediumtext;not null" json:"-"`
}
