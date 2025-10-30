package main

import (
	"os"
	"react-xlsx/internal/logs"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		logs.Fatalf("未找到.env文件,将使用环境变量")
	}

	opApiToken := os.Getenv("OPENAI_TOKEN")

	// ctx := context.Background()

	logs.Infof("start status: %s", "ok")
	logs.Tokenf("openai token: %s", opApiToken)
}
