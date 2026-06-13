package itying

import (
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type DefaultController struct{}

func (con DefaultController) Index(c *gin.Context) {
	//设置sessions
	session := sessions.Default(c)
	//配置session的过期时间
	session.Options(sessions.Options{
		MaxAge: 3600 * 6, // 6小时过期  MaxAge 单位是秒
	})
	session.Set("username", "张三111")
	session.Save() //设置session 必修调用

	c.HTML(http.StatusOK, "default/index.html", gin.H{
		"msg": "我是一个msg",
		"t":   time.Now().Unix(),
	})
}

func (con DefaultController) News(c *gin.Context) {
	//获取cookies
	session := sessions.Default(c)
	username := session.Get("username")
	c.String(200, "username=%v", username)
}

// func (con DefaultController) Shop(c *gin.Context) {
// 	//获取cookies
// 	username, _ := c.Cookie("username")
// 	c.String(200, "username=%v", username)
// }
