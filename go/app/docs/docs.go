// Package docs は API の仕様（OpenAPI）と、それを表示する Swagger UI を配信する。
//
// 仕様は openapi.yaml に手で書く。API を変えたら、このファイルも合わせて直す。
package docs

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed openapi.yaml
var spec []byte

//go:embed swagger.html
var page []byte

// Register は GET /docs（Swagger UI）と GET /docs/openapi.yaml を登録する。
// 認証のミドルウェアより前に登録すること（仕様を見るのに認証はいらない。
// 「Try it out」で API を呼ぶときは、画面の Authorize で認証情報を入れる）。
func Register(r gin.IRoutes) {
	r.GET("/docs", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", page)
	})
	r.GET("/docs/openapi.yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/yaml; charset=utf-8", spec)
	})
}
