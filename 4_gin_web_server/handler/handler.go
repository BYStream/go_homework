package handler

import (
	"net/http"

	"github.com/test/go_homework/4_gin_web_server/service"

	"github.com/gin-gonic/gin"
)

type UserCtrl struct{}

// 用户注册
func (u *UserCtrl) Register(c *gin.Context) {
	err := service.UserRegister(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}

// 用户登录
func (u *UserCtrl) Login(c *gin.Context) {
	err := service.UserLogin(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}

type PostCtrl struct{}

func (p *PostCtrl) Add(c *gin.Context) {
	err := service.PostAdd(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}
func (p *PostCtrl) Query(c *gin.Context) {
	err := service.PostQuery(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}
func (p *PostCtrl) QueryList(c *gin.Context) {
	err := service.PostQueryList(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}
func (p *PostCtrl) Edit(c *gin.Context) {
	err := service.PostEdit(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}
func (p *PostCtrl) Delete(c *gin.Context) {
	err := service.PostDelete(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}

type CommentsCtrl struct{}

func (cc *CommentsCtrl) Create(c *gin.Context) {
	err := service.CreateComment(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}
func (cc *CommentsCtrl) Query(c *gin.Context) {
	err := service.QueryComment(c)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}
