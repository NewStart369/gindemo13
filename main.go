package main

import (
	"fmt"
	"gindemo09/models"
	"gindemo09/routers"
	"html/template"
	"os"

	// "github.com/gin-contrib/sessions"
	// "github.com/gin-contrib/sessions/redis"

	"github.com/gin-gonic/gin"
)

func Println(str1 string, str2 string) string {
	fmt.Println(str1, str2)
	return str1 + "-----" + str2
}

func main() {
	r := gin.Default()

	wd, err := os.Getwd()
	if err != nil {
		fmt.Println("Getwd error:", err)
	} else {
		fmt.Println("WD:", wd)
	}

	_ = r.SetTrustedProxies(nil)

	// 注册模版函数（要在loadHTMLGLOB 之前）
	r.SetFuncMap(template.FuncMap{
		"UnixToTime": models.UnixToTime,
		"Println":    Println,
	})

	// =========================
	// ✅ Redis Session 配置（重点）
	// =========================

	// 6) 创建 Redis Store
	// 参数解释：
	// 10            -> 连接池大小（并发越高可调大）
	// "tcp"         -> 网络类型
	// "127.0.0.1:6379" -> Redis 地址（你本机 Redis 在 6379）
	// ""            -> Redis 密码（没有就空字符串）
	// []byte(...)   -> session 加密/签名 key
	//store, err := redis.NewStore(10, "tcp", "127.0.0.1:6379", "string", []byte("secret1111"))
	//store, err := redis.NewStore(10, "tcp", "127.0.0.1:6379", "", "secret1111")
	//store, err := redis.NewStore(10, "tcp", "127.0.0.1:6379", "", "secret1111")
	//store, err := redis.NewStore(10, "tcp", "127.0.0.1:6379", "", "secret1111")
	// if err != nil {
	// 	// 连接 Redis 失败就直接退出，避免你误以为 session 已经进 Redis
	// 	panic(err)
	// }
	// store, err := redis.NewStore(
	// 	10,
	// 	"tcp",
	// 	"127.0.0.1:6379",
	// 	"",                   // username：Redis 6 ACL 用户名（一般不用）
	// 	"",                   // password：你 Redis 没密码，所以必须空
	// 	[]byte("secret1111"), // 这是 session 的认证/加密 key（不是 Redis 密码）
	// )
	// if err != nil {
	// 	panic(err)
	// }
	// 7) 注册 session 中间件
	// "mysession" 是浏览器里 cookie 的名字
	// 真实 session 数据会存进 Redis
	// r.Use(sessions.Sessions("mysession", store))

	// 加载模版,静态目录（都要在run 之前）
	r.LoadHTMLGlob("templates/**/**/*.html")
	r.Static("/static", "./static")

	// store, _ := redis.NewStore(10, "tcp", "localhost:6379", "", []byte("secret1111"))
	// r.Use(sessions.Sessions("mysession", store))

	//  注册路由（只在这里®注册，不要从写r.GET("/")
	routers.AdminRoutersInit(r)
	routers.ApiRoutersInit(r)
	routers.DefaultRoutersInit(r)

	// 你要用8081就访问 http://localhost:8081

	fmt.Println("Server starting at http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		fmt.Println("Run error:", err)
	}
}
