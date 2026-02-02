package config

import "os"

// Config アプリケーション設定
type Config struct {
	Port           string // サーバーポート
	MenuAPIBaseURL string // go-menu APIのベースURL
}

// NewConfig は環境変数から設定を読み込みます
func NewConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	menuAPIBaseURL := os.Getenv("MENU_API_BASE_URL")
	if menuAPIBaseURL == "" {
		menuAPIBaseURL = "http://localhost:8080"
	}

	return &Config{
		Port:           port,
		MenuAPIBaseURL: menuAPIBaseURL,
	}
}
