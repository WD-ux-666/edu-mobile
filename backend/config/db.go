// config/db.go
// Node.js 对应：mysql2.createPool() + dotenv
package config

import (
	"fmt"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// DB 是全局数据库连接池（相当于 Node 里 module.exports = pool）
var DB *gorm.DB

// InitDB 初始化数据库连接
// 从环境变量读配置，和 Node 里 process.env 一样
func InitDB() {
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")

	// GORM 的 MySQL DSN（数据源名）格式
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, pass, host, port, name,
	)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("数据库连接失败: %v", err))
	}
	fmt.Println("✅ 数据库连接成功")
}
