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

	aiKey := os.Getenv("DS_KEY")

	// ctx := context.Background()

	logs.Infof("start status: %s", "ok")
	logs.Tokenf("ai key: %s", aiKey)

}
