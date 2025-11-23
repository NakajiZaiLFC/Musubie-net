package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// 環境変数読み込み
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	// Ginのモード設定
	if env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// ルーター初期化
	router := gin.Default()

	// ヘルスチェック
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"env":    env,
		})
	})

	// APIルート
	v1 := router.Group("/api/v1")
	{
		// TODO: ハンドラーの登録
		v1.GET("/campaigns", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "campaigns endpoint",
			})
		})
	}

	// サーバー起動
	addr := fmt.Sprintf(":%s", port)
	log.Printf("Starting server on %s (env: %s)", addr, env)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
