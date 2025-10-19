// 题目3：钩子函数
// 要求 ：继续使用博客系统的模型。
// 为 Post 模型添加一个钩子函数，在文章创建时自动更新用户的文章数量统计字段。
// 为 Comment 模型添加一个钩子函数，在评论删除时检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"。

package main

import (
	"fmt"

	"github.com/glebarez/sqlite" // SQLite 驱动
	"gorm.io/gorm"
)

// 1. 扩展 User 模型，添加文章数量统计字段
type User struct {
	gorm.Model
	Username  string
	Email     string
	PostCount int    // 文章数量统计
	Posts     []Post `gorm:"foreignKey:UserID"`
}

// 2. 扩展 Post 模型，添加评论状态字段
type Post struct {
	gorm.Model
	Title        string
	Content      string
	UserID       uint
	User         User
	Comments     []Comment `gorm:"foreignKey:PostID"`
	CommentState string    // 评论状态："有评论"、"无评论"
}

// 3. Comment 模型保持不变
type Comment struct {
	gorm.Model
	Content string
	PostID  uint
	Post    Post
	UserID  uint
	User    User
}

// 4. Post 模型的创建钩子：在文章创建后更新用户的文章数量
func (p *Post) AfterCreate(tx *gorm.DB) error {
	// 更新用户的 PostCount 字段（自增1）
	return tx.Model(&User{}).
		Where("id = ?", p.UserID).
		Update("post_count", gorm.Expr("post_count + ?", 1)).
		Error
}

// 5. Comment 模型的删除钩子：在评论删除后检查文章评论数量，更新状态
func (c *Comment) AfterDelete(tx *gorm.DB) error {
	// 步骤1：查询当前文章的剩余评论数量
	var commentCount int64
	if err := tx.Model(&Comment{}).
		Where("post_id = ?", c.PostID).
		Count(&commentCount).Error; err != nil {
		return err
	}

	// 步骤2：根据评论数量更新文章的 CommentState
	state := "有评论"
	if commentCount == 0 {
		state = "无评论"
	}

	return tx.Model(&Post{}).
		Where("id = ?", c.PostID).
		Update("comment_state", state).
		Error
}

func main() {
	// 连接数据库
	db, err := gorm.Open(sqlite.Open("blog.db"), &gorm.Config{})
	if err != nil {
		panic("Database Connected Failed: " + err.Error())
	}

	// 自动迁移表结构（添加新字段）
	db.AutoMigrate(&User{}, &Post{}, &Comment{})

	// 测试 Post 钩子：创建文章后自动更新用户文章数量
	testPostHook(db)

	// 测试 Comment 钩子：删除评论后更新文章评论状态
	testCommentHook(db)
}

// 测试 Post.AfterCreate 钩子
func testPostHook(db *gorm.DB) {
	// 创建测试用户
	user := User{Username: "hooktest", Email: "hook@example.com"}
	db.FirstOrCreate(&user, User{Username: "hooktest"})
	fmt.Printf("创建文章前用户的文章数: %d\n", user.PostCount)

	// 创建新文章（触发 AfterCreate 钩子）
	newPost := Post{Title: "钩子测试文章", Content: "测试文章数量自动更新", UserID: user.ID}
	db.Create(&newPost)

	// 查询更新后的用户信息
	db.First(&user, user.ID)
	fmt.Printf("创建文章后用户的文章数: %d\n", user.PostCount)
}

// 测试 Comment.AfterDelete 钩子
func testCommentHook(db *gorm.DB) {
	// 获取测试文章（假设存在ID=1的文章）
	var post Post
	db.First(&post, 1)
	fmt.Printf("\n初始文章评论状态: %s\n", post.CommentState)

	// 创建一条评论
	comment := Comment{Content: "测试评论删除", PostID: post.ID, UserID: post.UserID}
	db.Create(&comment)
	db.First(&post, 1)
	fmt.Printf("添加评论后文章状态: %s\n", post.CommentState)

	// 删除评论（触发 AfterDelete 钩子）
	db.Delete(&comment)
	db.First(&post, 1)
	fmt.Printf("删除评论后文章状态: %s\n", post.CommentState)
}
