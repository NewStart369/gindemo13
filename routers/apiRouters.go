package routers

import (
	"gindemo09/controllers/api"

	"github.com/gin-gonic/gin"
)

func ApiRoutersInit(r *gin.Engine) {
	apiRouters := r.Group("/api")
	{

		apiRouters.GET("/", api.ApiController{}.Index)

		apiRouters.GET("/userlist", api.ApiController{}.Userlist)

		apiRouters.GET("/pilist", api.ApiController{}.Pilist)

		// apiRouters.GET("/cart", func(c *gin.Context) {
		// 	c.String(200, "我是一个api接口-cart")
		// })
	}
}
