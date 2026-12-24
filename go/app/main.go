package main

import (
	"log"
	"time"

	controller "Stay_watch/controller"
	"Stay_watch/docs"
	"Stay_watch/middleware"
	"Stay_watch/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

func main() {
	log.Println("Start Server")
	service.StartPatternBatch()
	SetUpServer().Run(":8082")
	// v1.GET("/list/simultaneous/:user_id", controller.SimultaneousStayUserList
}

func SetUpServer() *gin.Engine {
	engine := gin.Default()
	// ミドルウェア
	// engine.Use(middleware.RecordUaAndTime)
	// CRUD 書籍
	engine.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*", "http://localhost:3000", "https://stay-watch-front.vercel.app"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders: []string{
			"Access-Control-Allow-Credentials",
			"Access-Control-Allow-Headers",
			"Content-Type",
			"Content-Length",
			"Accept-Encoding",
			"Authorization",
			"X-API-Key",
		},
		AllowCredentials: true,
		MaxAge:           24 * time.Hour,
	}))

	// API の仕様（Swagger UI）。認証より前に登録する
	docs.Register(engine)

	// トークンの検証やAPIキーの検証
	engine.Use(middleware.AuthCheck())

	versionEngine := engine.Group("api/v1")
	{
		versionEngine.GET("/stayers", controller.Stayer)
		versionEngine.POST("/stayers", controller.Beacon)
		versionEngine.GET("/logs", controller.GetLogs)
		versionEngine.GET("/logs/gantt", controller.LogGantt)
		versionEngine.GET("/users/:communityId", controller.UserList)
		versionEngine.GET("/users/extended", controller.ExtendedUserList)
		versionEngine.POST("/users", controller.CreateUser)
		versionEngine.POST("/users/key", controller.CreateUserKey)
		versionEngine.PUT("/users", controller.UpdateUser)
		versionEngine.DELETE("/users/:userId", controller.DeleteUser)
		versionEngine.GET("/admin/users/:communityId", controller.AdminUserList)
		versionEngine.POST("/admin/resources/backup", controller.BackUpDB)
		versionEngine.GET("/check", controller.Check)
		versionEngine.POST("/attendance", controller.Attendance)
		versionEngine.GET("/rooms/:communityID", controller.GetRoomsByCommunityID)
		versionEngine.PUT("/rooms", controller.UpdateRoom)
		versionEngine.GET("/tags/:communityId", controller.GetTagsByCommunityIdHandler)
		versionEngine.GET("/beacons", controller.GetBeacon)
		versionEngine.GET("/communities/:userId", controller.GetCommunityByUserIdHandler)
		versionEngine.GET("/buildings/editor", controller.GetBuildingsEditor)
		versionEngine.GET("/signup", controller.SignUp)
		versionEngine.GET("/prediction/probability/:action", controller.GetProbability)
		versionEngine.GET("/prediction/time/:action", controller.GetPredictionTime)
		versionEngine.GET("/prediction/day", controller.GetPredictionDay)
		versionEngine.GET("/prediction/remaining/visit", controller.GetRemainingVisit)
		versionEngine.GET("/prediction/pattern", controller.GetPredictionPattern)
		versionEngine.GET("/admin/closed-days", controller.GetClosedDays)
		versionEngine.POST("/admin/closed-days", controller.CreateClosedDay)
		versionEngine.DELETE("/admin/closed-days/:date", controller.DeleteClosedDay)
		versionEngine.GET("/open-days", controller.GetOpenDays)
	}

	return engine
}
