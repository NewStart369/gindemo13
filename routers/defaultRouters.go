package routers

import (
	"gindemo09/controllers/itying"

	"github.com/gin-gonic/gin"
)

func DefaultRoutersInit(r *gin.Engine) {
	defaultRouters := r.Group("/")
	{
		defaultRouters.GET("/", itying.DefaultController{}.Index)
		defaultRouters.GET("/news", itying.DefaultController{}.News)
		//defaultRouters.GET("/shop", itying.DefaultController{}.Shop)
		//defaultRouters.GET("/DeleteCookie", itying.DefaultController{}.DeleteCookie)
	}
}
