package controller

import (
	"net/http"
	"strconv"
	"time"

	"Stay_watch/calendar"
	"Stay_watch/service"

	"github.com/gin-gonic/gin"
)

// user-id（複数可）を読む
func parseUserIDs(c *gin.Context) ([]int64, bool) {
	u := c.QueryArray("user-id")
	if len(u) == 0 {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameter: user-id is required."})
		return nil, false
	}
	ids := make([]int64, 0, len(u))
	for _, s := range u {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameter: user-id must be an integer."})
			return nil, false
		}
		if id <= 0 {
			c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": "Invalid query parameter: user-id must be greater than 0."})
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

// 1 人・1 曜日の予測（来訪率 r、144 点の在室確率、来訪・退室の CDF、代表時刻）
// GET /prediction/day?user-id=&weekday=
func GetPredictionDay(c *gin.Context) {
	ids, ok := parseUserIDs(c)
	if !ok {
		return
	}
	weekday, err := strconv.Atoi(c.DefaultQuery("weekday", "0"))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameter: weekday must be an integer."})
		return
	}
	if weekday < 0 || weekday > 6 {
		c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": "Invalid query parameter: weekday must be in 0-6."})
		return
	}
	res, err := service.PredictionDayService{}.GetDay(ids, weekday)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// 今日まだ来ていない人がこれから来る確率と、今日の入退室の状況
// GET /prediction/remaining/visit?user-id=&time=
func GetRemainingVisit(c *gin.Context) {
	ids, ok := parseUserIDs(c)
	if !ok {
		return
	}
	now := time.Now().In(calendar.JST)
	minutes := float64(now.Hour()*60 + now.Minute())
	if t := c.Query("time"); t != "" {
		parsed, err := time.Parse("15:04", t)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameter: time must be in the format HH:MM."})
			return
		}
		minutes = float64(parsed.Hour()*60 + parsed.Minute())
	}
	res, err := service.PredictionDayService{}.GetRemainingVisit(ids, minutes)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// 層 3（日のパターン、試作）：日の型と、型から作った在室確率
// GET /prediction/pattern?user-id=&weekday=&lambda=
func GetPredictionPattern(c *gin.Context) {
	ids, ok := parseUserIDs(c)
	if !ok {
		return
	}
	weekday, err := strconv.Atoi(c.DefaultQuery("weekday", "0"))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameter: weekday must be an integer."})
		return
	}
	if weekday < 0 || weekday > 6 {
		c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": "Invalid query parameter: weekday must be in 0-6."})
		return
	}
	lambda := service.DefaultPatternLambda
	if s := c.Query("lambda"); s != "" {
		lambda, err = strconv.ParseFloat(s, 64)
		if err != nil || lambda < 0 {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameter: lambda must be a non-negative number."})
			return
		}
	}
	res, err := service.PredictionPatternService{}.Get(ids, weekday, lambda)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}
