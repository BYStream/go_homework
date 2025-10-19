package main

import (
	"fmt"

	"github.com/test/go_homework/4_gin_web_server/db"
	"github.com/test/go_homework/4_gin_web_server/router"

	"github.com/gin-gonic/gin"
)

func main() {

	// 初始化数据库
	fmt.Println("Initializing Databases...")
	db.InitDB()
	fmt.Println("Databases Initialized")

	// 启动 HTTP 服务器
	fmt.Println("Initializing HTTP Server...")
	server := gin.Default()

	// 注册路由
	router.Routes(server)

	server.Run(":8080")
	fmt.Println("HTTP Server Initialized，listening and serving HTTP on :8080")

	fmt.Println("Application Initialized")
}
