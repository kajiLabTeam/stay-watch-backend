package model

type StayerGetResponse struct {
	ID     int64            `json:"id"`
	Name   string           `json:"name"`
	Room   string           `json:"room"`
	RoomID int              `json:"roomId"`
	Tags   []TagGetResponse `json:"tags"`
}

type TagGetResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type LogJSON struct {
	ID      int64  `json:"id"`
	StartAt string `json:"startAt"`
	EndAt   string `json:"endAt"`
	Room    string `json:"room"`
	Name    string `json:"name"`
}

type GetLogResponse struct {
	Logs  []LogJSON `json:"logs"`
	Count int64     `json:"count"`
}

type UserInformationGetResponse struct {
	ID   int64            `json:"id"`
	Name string           `json:"name"`
	Tags []TagGetResponse `json:"tags"`
}

type ExtendedUserInformationGetResponse struct {
	ID    int64            `json:"id"`
	Name  string           `json:"name"`
	Tags  []TagGetResponse `json:"tags"`
	Uuid  string           `json:"uuid"`
	Email string           `json:"email"`
	Role  int64            `json:"role"`
}

type UserRoleCommunityGetResponse struct {
	ID            int64  `json:"id"`
	UUID          string `json:"uuid"`
	Name          string `json:"name"`
	Role          int64  `json:"role"`
	CommunityId   int64  `json:"communityId"`
	CommunityName string `json:"communityName"`
}

type UserKeyPostResponse struct {
	ID            int64    `json:"id"`
	UUID          string   `json:"uuid"`
	Name          string   `json:"name"`
	Tags          []string `json:"tags"`
	Email         string   `json:"email"`
	Role          int64    `json:"role"`
	BeaconID      int64    `json:"beaconId"`
	CommunityID   int64    `json:"communityId"`
	CommunityName string   `json:"communityName"`
}

type RoomStayTime struct {
	Date      string     `json:"date"`
	TimeRooms []TimeRoom `json:"timeRooms"`
}

type TimeRoom struct {
	Times []int  `json:"times"`
	Name  string `json:"name"`
	ID    int    `json:"id"`
}

type SimulataneousStayLogGetResponse struct {
	ID    int64             `json:"id"`
	Date  string            `json:"date"`
	Rooms []RoomGetResponse `json:"rooms"`
}

type RoomGetResponse struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	StayTimes []StayTime `json:"stayTimes"`
}

type StayTime struct {
	ID       int64  `json:"id"`
	UserName string `json:"userName"`
	StartAt  int64  `json:"startAt"`
	EndAt    int64  `json:"endAt"`
	Color    string `json:"color"`
}

type SimultaneousStayUserGetResponse struct {
	Date  string `json:"date"`
	Names []Name `json:"names"`
}

type Name struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type RequestBody struct {
	Text string `json:"text"`
}

type RegistrationUserForm struct {
	ID    int64  `form:"id"`
	Email string `form:"email"`
	Name  string `form:"name"`
	Role  int64  `form:"role"`
}

// バックエンドからフロントへ返すユーザ情報
type UserEditorResponse struct {
	ID                  int64            `json:"id"`
	Name                string           `json:"name"`
	Uuid                string           `json:"uuid"`
	Email               string           `json:"email"`
	Role                int64            `json:"role"`
	BeaconUuidEditable  bool             `json:"beaconUuidEditable"`
	BeaconName          string           `json:"beaconName"`
	PrivBeaconKeySuffix string           `json:"privBeaconKeySuffix"`
	Tags                []TagGetResponse `json:"tags"`
}

// フロントからバックエンドへ送られてきた新規作成ユーザ情報
type UserCreateRequest struct {
	Name        string   `json:"name"`
	Uuid        string   `json:"uuid"`
	Email       string   `json:"email"`
	Role        int64    `json:"role"`
	CommunityId int64    `json:"communityId"`
	BeaconName  string   `json:"beaconName"`
	TagNames    []string `json:"tagNames"`
	PrivateKey  string   `json:"privateKey"`
}

type UserKeyPostRequest struct {
	BeaconID      *int64  `json:"beaconId"`
	PrivBeaconKey *string `json:"key"`
}

// フロントからバックエンドへ送られてきた更新するユーザ情報
type UserUpdateRequest struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Uuid        *string  `json:"uuid"`
	Email       *string  `json:"email"`
	Role        *int64   `json:"role"`
	CommunityId *int64   `json:"communityId"`
	BeaconName  string   `json:"beaconName"`
	TagNames    []string `json:"tagNames"`
	PrivateKey  *string  `json:"privateKey"`
}

type BeaconRoom struct {
	Beacons []*BeaconSignal `json:"beacons"`
	RoomID  int64           `json:"roomId"`
}

type BeaconSignal struct {
	Uuid string `json:"uuid" form:"uuid"`
	Msd  string `json:"msd"  form:"msd"`
	Rssi int64  `json:"rssi" form:"rssi"`
}

type BeaconGetResponse struct {
	BeaconId     int64  `json:"beaconId"`
	BeaconName   string `json:"beaconName"`
	UuidEditable bool   `json:"uuidEditable"`
}

type RoomEditorForm struct {
	RoomID     int64     `json:"roomId"`
	RoomName   string    `json:"roomName"`
	Polygon    [][]int64 `json:"polygon"`
	BuildingID int64     `json:"buildingId"`
}

type RoomsGetResponse struct {
	RoomID        int64     `json:"roomId"`
	Name          string    `json:"roomName"`
	CommunityName string    `json:"communityName"`
	BuildingName  string    `json:"buildingName"`
	Polygon       [][]int64 `json:"polygon"`
	BuildingId    int64     `json:"buildingId"`
}

type BuildingsEditorGetResponse struct {
	BuildingID   int64  `json:"buildingId"`
	Name         string `json:"buildingName"`
	MapImagePath string `json:"buildingImagePath"`
}

type CommunityGetResponse struct {
	CommunityId int64  `json:"id"`
	Name        string `json:"name"`
}

type TagsNamesGetResponse struct {
	Name string `json:"tagName"`
}

type TagsGetResponse struct {
	Id   int64  `json:"id"`
	Name string `json:"name"`
}

type ProbabilityResponse struct {
	Weekday   int                 `json:"weekday"`
	Time      string              `json:"time"`
	IsForward bool                `json:"isForward"`
	Result    []ProbabilityResult `json:"result"`
}

type ProbabilityResult struct {
	UserID      int64   `json:"userId"`
	Probability float64 `json:"probability"`
}

type PredictionResponse struct {
	Weekday int                `json:"weekday"`
	Result  []PredictionResult `json:"result"`
}

type PredictionResult struct {
	UserID         int64  `json:"userId"`
	PredictionTime string `json:"predictionTime"`
}

// 閉室日 1 件（日付は "2006-01-02" 形式）
type ClosedDayResponse struct {
	Date   string `json:"date"`
	Reason string `json:"reason"`
}

// 閉室日の登録リクエスト
type ClosedDayRequest struct {
	Date   string `json:"date" binding:"required"`
	Reason string `json:"reason"`
}

// 開室日の一覧
type OpenDaysResponse struct {
	From     string   `json:"from"`
	To       string   `json:"to"`
	OpenDays []string `json:"openDays"`
}

// 1 人・1 曜日の予測（統合計画の層 1・層 2）
type PredictionDayResponse struct {
	Weekday int                   `json:"weekday"`
	Result  []PredictionDayResult `json:"result"`
}

type PredictionDayResult struct {
	UserID int64 `json:"userId"`
	// その曜日に来る確率 r
	Rate float64 `json:"rate"`
	// 0:00 から 10 分刻み 144 点の在室確率
	Presence []float64 `json:"presence"`
	// 来る日に限った来訪・退室時刻の CDF（0〜1、10 分刻み 144 点）。その曜日に来たことがなければ null
	VisitCDF     []float64 `json:"visitCdf"`
	DepartureCDF []float64 `json:"departureCdf"`
	// 代表時刻（GMM の重みが最大の成分の中心）。データがなければ ""
	RepresentativeVisit     string `json:"representativeVisit"`
	RepresentativeDeparture string `json:"representativeDeparture"`
}

// 今日のこれから来る確率と、今日の入退室の状況
type RemainingVisitResponse struct {
	Time    string                 `json:"time"`
	Weekday int                    `json:"weekday"`
	Result  []RemainingVisitResult `json:"result"`
}

type RemainingVisitResult struct {
	UserID int64 `json:"userId"`
	// 今日すでに来たか（在室中を含む）
	Arrived bool `json:"arrived"`
	// 今在室しているか
	InRoom bool `json:"inRoom"`
	// 今日来て今は退室しているとき、最後の退室時刻 "HH:MM"。それ以外は null
	LeftAt *string `json:"leftAt"`
	// 一時的な退室とみなす長さ D（分）
	GraceMinutes float64 `json:"graceMinutes"`
	// まだ来ていないとき、これから来る確率 r(1−F(t))/(1−r·F(t))。来ていれば null
	Probability *float64 `json:"probability"`
}
