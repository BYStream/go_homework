package service

import (
	"fmt"
	"net/http"

	"github.com/test/go_homework/4_gin_web_server/db"
	"github.com/test/go_homework/4_gin_web_server/middleware"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// 注册
func UserRegister(c *gin.Context) error {
	var user db.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return err
	}

	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "password encryption failed"})
		return err
	}
	user.Password = string(hashedPassword)

	if err := db.Conn.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "save user data failed"})
		return err
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Register Successful"})
	return nil
}

// 登录
func UserLogin(c *gin.Context) error {
	// 登录用户
	var user db.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return err
	}
	fmt.Println(db.Conn)

	// 数据库的用户
	var dbUser db.User
	if result := db.Conn.Where("username = ?", user.Username).First(&dbUser); result.Error != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return result.Error
	}

	// 验证密码
	compareErr := bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(user.Password))
	if compareErr != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return compareErr
	}

	// 生成JWT token
	token, err := middleware.GenerateJWT(dbUser.Username, dbUser.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return err
	}

	c.JSON(http.StatusOK, gin.H{
		"token":  token,
		"userId": dbUser.ID,
	})

	return nil
}

/*
回复的CURD与用户登录类似，所以并未实装，测试时仅仅测试回复登录验证中间件是否正常工作。
*/
func CreateComment(c *gin.Context) error {
	return nil
}
func QueryComment(c *gin.Context) error {
	return nil
}

func PostAdd(c *gin.Context) error {
	return nil
}
func PostQuery(c *gin.Context) error {
	return nil
}
func PostQueryList(c *gin.Context) error {
	return nil
}
func PostEdit(c *gin.Context) error {
	return nil
}
func PostDelete(c *gin.Context) error {
	return nil
}
