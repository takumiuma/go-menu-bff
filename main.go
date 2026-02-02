package main

import (
	"log"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gin-gonic/gin"

	"go-menu-bff/graph"
	"go-menu-bff/internal/client"
	"go-menu-bff/internal/config"
	"go-menu-bff/internal/middleware"
)

func main() {
	// 設定を読み込み
	cfg := config.NewConfig()

	// HTTPクライアントを作成
	menuClient := client.NewMenuClient(cfg.MenuAPIBaseURL)

	// リゾルバを作成
	resolver := graph.NewResolver(menuClient)

	// GraphQLサーバーを作成
	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{Resolvers: resolver}))

	// Ginエンジンを作成
	r := gin.Default()

	// ミドルウェアを設定
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.GinContextToContextMiddleware())

	// GraphQL Playground
	r.GET("/", func(c *gin.Context) {
		playground.Handler("GraphQL Playground", "/query").ServeHTTP(c.Writer, c.Request)
	})

	// GraphQL エンドポイント
	r.POST("/query", func(c *gin.Context) {
		srv.ServeHTTP(c.Writer, c.Request)
	})

	// サーバーを起動
	log.Printf("GraphQL BFF サーバーを起動します: http://localhost:%s/", cfg.Port)
	log.Printf("GraphQL Playground: http://localhost:%s/", cfg.Port)
	log.Printf("GraphQL エンドポイント: http://localhost:%s/query", cfg.Port)
	log.Printf("バックエンド API: %s", cfg.MenuAPIBaseURL)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("サーバーの起動に失敗しました: %v", err)
	}
}
