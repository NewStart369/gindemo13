package admin

import (
	"fmt"
	"gindemo09/models"
	"net/http"
	"path"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	BaseController
}

func (con UserController) Index(c *gin.Context) {
	//查询数据库
	// userList := []models.User{}
	// models.DB.Find(&userList)

	// c.JSON(200, gin.H{
	// 	"result": userList,
	// })
	//c.String(200, "用户列表--")
	//con.success(c)
	// 查询age 大于20的用户
	userlist := []models.User{}
	models.DB.Where("age > ?", 20).Find(&userlist)
	c.JSON(200, gin.H{
		"result": userlist,
	})

}

func (con UserController) Add(c *gin.Context) {
	user := models.User{
		Username: "itying GORM",
		Age:      22,
		Email:    "222@qq.com",
		AddTime:  int(models.GetUnix()),
	}
	models.DB.Create(&user)
	fmt.Println(user)
	c.String(200, "增加数据成功")
}

func (con UserController) Edit(c *gin.Context) {
	// //查询ID 等于6 的数据
	// user := models.User{Id: 6}
	// models.DB.Find(&user)
	// //更新数据
	// user.Username = "哈哈"
	// user.Email = "itying@qq.com"

	// models.DB.Save(&user)
	//更新单个列
	// user := models.User{}
	// models.DB.Model(&user).Where("id = ?", 6).Update("username", "哈哈哈哈")
	user := models.User{}
	models.DB.Where("id = ?", 6).Find(&user)
	user.Username = "哈哈"
	user.Email = "aaa@qq.com"
	user.AddTime = int(models.GetUnix())
	models.DB.Save(&user)
	c.String(200, "修改用户成功")
}

// func (con UserController) Add(c *gin.Context) {

// 	// c.HTML(http.StatusOK, "admin/user/add.html", gin.H{
// 	// 	"title": "添加用户",
// 	// })

// }

func (con UserController) DoUpload(c *gin.Context) {
	username := c.PostForm("username")

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	files := form.File["face[]"]

	for _, file := range files {
		dst := path.Join("./static/upload", file.Filename)

		// 上传文件至指定目录
		c.SaveUploadedFile(file, dst)
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"username": username,
	})
}

// func (con UserController) Add(c *gin.Context) {
// 	user := models.User{
// 		Username: "itying",
// 		Age:      22,
// 		Email:    "222@qq.com",
// 		AddTime:  100001111,
// 	}
// 	models.DB.Create(&user)
// }

// // 修改用户
// func (con UserController) Edit(c *gin.Context) {
// 	c.String(200, "修改用户")
// }

// 删除用户
func (con UserController) Delete(c *gin.Context) {
	// user := models.User{Id: 6}
	// models.DB.Delete(&user)

	//删除数据
	user := models.User{}
	models.DB.Where("username = ?", "gorm").Delete(&user)
	c.String(200, "删除用户")
}
