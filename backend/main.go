// main.go —— 程序入口
// Node.js 对应：app.js / index.js
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/WD-ux-666/edu-mobile/backend/config"
	"github.com/WD-ux-666/edu-mobile/backend/routes"
)

func main() {
	// 1. 加载 .env（可选，没有也不崩）
	_ = godotenv.Load()

	// 2. 连数据库
	config.InitDB()

	// 3. 启动 Gin
	r := gin.Default()  // Default() = Logger + Recovery 两个中间件（Node 里的 morgan + 错误处理）

	// 4. 注册路由
	routes.Setup(r)

	// 5. 监听端口
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	fmt.Printf("🚀 后端启动: http://localhost:%s\n", port)
	log.Fatal(r.Run(":" + port))
}
