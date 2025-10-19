// 题目1：模型定义
// 假设你要开发一个博客系统，有以下几个实体： User （用户）、 Post （文章）、 Comment （评论）。
// 要求 ：
// 使用Gorm定义 User 、 Post 和 Comment 模型，其中 User 与 Post 是一对多关系（一个用户可以发布多篇文章）， Post 与 Comment 也是一对多关系（一篇文章可以有多个评论）。
// 编写Go代码，使用Gorm创建这些模型对应的数据库表。

package main

import (
	"fmt"

	"github.com/glebarez/sqlite" // SQLite 驱动
	"gorm.io/gorm"
)

// User 模型：用户
type User struct {
	gorm.Model        // 嵌入Gorm默认字段（ID, CreatedAt, UpdatedAt, DeletedAt）
	Username   string `gorm:"size:50;not null;unique"`  // 用户名（唯一，非空）
	Email      string `gorm:"size:100;not null;unique"` // 邮箱（唯一，非空）
	Posts      []Post `gorm:"foreignKey:UserID"`        // 一对多：一个用户有多篇文章
}

// Post 模型：文章
type Post struct {
	gorm.Model           // 嵌入Gorm默认字段
	Title      string    `gorm:"size:200;not null"`  // 文章标题（非空）
	Content    string    `gorm:"type:text;not null"` // 文章内容（长文本，非空）
	UserID     uint      `gorm:"not null"`           // 外键：关联用户ID（非空）
	User       User      `gorm:"foreignKey:UserID"`  // 关联的用户（反向引用）
	Comments   []Comment `gorm:"foreignKey:PostID"`  // 一对多：一篇文章有多个评论
}

// Comment 模型：评论
type Comment struct {
	gorm.Model        // 嵌入Gorm默认字段
	Content    string `gorm:"type:text;not null"` // 评论内容（非空）
	PostID     uint   `gorm:"not null"`           // 外键：关联文章ID（非空）
	Post       Post   `gorm:"foreignKey:PostID"`  // 关联的文章（反向引用）
	UserID     uint   `gorm:"not null"`           // 外键：评论者ID（非空）
	User       User   `gorm:"foreignKey:UserID"`  // 关联的用户（评论者）
}

func main() {
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic("Database Connected Failed: " + err.Error())
	}

	db.AutoMigrate(&User{})
	db.AutoMigrate(&Post{})
	db.AutoMigrate(&Comment{})

	fmt.Println("Tables Created Successfully!")
}
