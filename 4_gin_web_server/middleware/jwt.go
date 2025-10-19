package middleware

import (
	"fmt"
	"time"

	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// 全局配置
const (
	JWTSecretKey      = "blog-safe-secret-key" // JWT 签名密钥
	JWTExpirationTime = 24 * time.Hour         // 定义JWT过期时间
)

// 自定义 JWT 声明（包含用户名和角色）
type User struct {
	Uid      uint
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// 生成jwt
func GenerateJWT(username string, userID uint) (string, error) {
	claims := User{
		userID,
		username,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)), // 过期时间24小时
			IssuedAt:  jwt.NewNumericDate(time.Now()),                     // 签发时间
			NotBefore: jwt.NewNumericDate(time.Now()),                     // 生效时间
		},
	}
	// 使用HS256签名算法
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := t.SignedString([]byte(JWTSecretKey))
	return s, err
}

// 解析jwt
func ParseJWT(tokenString string) (*User, error) {
	t, err := jwt.ParseWithClaims(tokenString, &User{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(JWTSecretKey), nil
	})
	if claims, ok := t.Claims.(*User); ok && t.Valid {
		return claims, nil
	} else {
		return nil, err
	}
}

// 构造登录检查中间件
func LoginCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		fmt.Println(tokenString)
		token, err := ParseJWT(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}
		c.Set("user_id", token.ID)
		c.Next()
	}
}
