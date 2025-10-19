package router

import (
	"github.com/gin-gonic/gin"
	"github.com/test/go_homework/4_gin_web_server/handler"
	"github.com/test/go_homework/4_gin_web_server/middleware"
)

// 根据业务设立分组路由
func Routes(r *gin.Engine) {
	//静态页面路由
	r.Static("/stastic", "./assets")

	//用户路由
	userCtrl := &handler.UserCtrl{}
	u := r.Group("/api/user")
	{
		u.POST("/register", userCtrl.Register)
		u.POST("/login", userCtrl.Login)
	}

	//评论路由
	commentCtrl := &handler.CommentsCtrl{}
	comment := r.Group("/api/comments", middleware.LoginCheck())
	{
		comment.POST("/add", commentCtrl.Create)
		comment.GET("/query/:id", commentCtrl.Query)
	}

	//文章路由
	postCtrl := &handler.PostCtrl{}
	p := r.Group("/api/post", middleware.LoginCheck())
	{

		p.POST("/add", postCtrl.Add)
		p.GET("/query/:id", postCtrl.Query)
		p.GET("/queryList", postCtrl.QueryList)
		p.POST("/edit", postCtrl.Edit)
		p.POST("/delete", postCtrl.Delete)
	}
}
