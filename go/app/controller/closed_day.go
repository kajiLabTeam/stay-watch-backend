package controller

import (
	"errors"
	"net/http"
	"time"

	"Stay_watch/calendar"
	"Stay_watch/model"
	"Stay_watch/service"

	"github.com/gin-gonic/gin"
)

// 期間のクエリ（from, to）を読む。省略時は今日から 1 年前〜今日
func parseDateRange(c *gin.Context) (time.Time, time.Time, bool) {
	today := calendar.Today()
	from, to := today.AddDate(-1, 0, 0), today
	var err error
	if f := c.Query("from"); f != "" {
		if from, err = calendar.ParseDate(f); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameter: from must be YYYY-MM-DD."})
			return from, to, false
		}
	}
	if t := c.Query("to"); t != "" {
		if to, err = calendar.ParseDate(t); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameter: to must be YYYY-MM-DD."})
			return from, to, false
		}
	}
	if err := calendar.ValidateDateRange(from, to); err != nil {
		c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return from, to, false
	}
	return from, to, true
}

// 閉室日の一覧
// GET /admin/closed-days?from=&to=
func GetClosedDays(c *gin.Context) {
	from, to, ok := parseDateRange(c)
	if !ok {
		return
	}
	days, err := service.ClosedDayService{}.List(from, to)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	res := make([]model.ClosedDayResponse, 0, len(days))
	for _, d := range days {
		res = append(res, model.ClosedDayResponse{Date: d.Date.Format(calendar.DateLayout), Reason: d.Reason})
	}
	c.JSON(http.StatusOK, res)
}

// 閉室日の登録
// POST /admin/closed-days
func CreateClosedDay(c *gin.Context) {
	var req model.ClosedDayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: date is required."})
		return
	}
	date, err := calendar.ParseDate(req.Date)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: date must be YYYY-MM-DD."})
		return
	}
	if err := (service.ClosedDayService{}).Create(date, req.Reason); err != nil {
		if errors.Is(err, service.ErrClosedDayExists) {
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, model.ClosedDayResponse{Date: req.Date, Reason: req.Reason})
}

// 閉室日の削除
// DELETE /admin/closed-days/:date
func DeleteClosedDay(c *gin.Context) {
	date, err := calendar.ParseDate(c.Param("date"))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid path parameter: date must be YYYY-MM-DD."})
		return
	}
	if err := (service.ClosedDayService{}).Delete(date); err != nil {
		if service.IsNotFound(err) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// 開室日の一覧（閉室日として登録されていない日）
// GET /open-days?from=&to=
func GetOpenDays(c *gin.Context) {
	from, to, ok := parseDateRange(c)
	if !ok {
		return
	}
	days, err := service.ClosedDayService{}.OpenDays(from, to)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, model.OpenDaysResponse{
		From:     from.Format(calendar.DateLayout),
		To:       to.Format(calendar.DateLayout),
		OpenDays: days,
	})
}
