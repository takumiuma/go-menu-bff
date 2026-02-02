package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// AuthKey はコンテキストに保存する認証トークンのキー
const AuthKey = "authToken"

// CORSMiddleware はCORS設定を返します
func CORSMiddleware() gin.HandlerFunc {
	return cors.New(cors.Config{
		// アクセスを許可するオリジン
		AllowOrigins: []string{"*"},
		// アクセスを許可するHTTPメソッド
		AllowMethods: []string{
			"GET",
			"POST",
			"OPTIONS",
		},
		// 許可するHTTPリクエストヘッダ
		AllowHeaders: []string{
			"Accept",
			"Accept-Encoding",
			"Accept-Language",
			"Access-Control-Allow-Credentials",
			"Access-Control-Allow-Headers",
			"Content-Type",
			"Content-Length",
			"Authorization",
			"Connection",
			"Host",
			"Origin",
			"Referer",
			"User-Agent",
		},
		// cookieなどの情報を必要とするかどうか
		AllowCredentials: false,
		// preflightリクエストの結果をキャッシュする時間
		MaxAge: 24 * time.Hour,
	})
}

// GinContextToContextMiddleware はGin ContextをGraphQL Contextに追加します
func GinContextToContextMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Authorizationヘッダーを取得してコンテキストに保存
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			c.Set(AuthKey, authHeader)
		}
		c.Next()
	}
}
