// 题目2：关联查询
// 基于上述博客系统的模型定义。
// 要求 ：
// 编写Go代码，使用Gorm查询某个用户发布的所有文章及其对应的评论信息。
// 编写Go代码，使用Gorm查询评论数量最多的文章信息。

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

type ResTop struct {
	ID           uint
	Title        string
	CommentCount int64
}

// getUserPostsWithComments 查询指定用户的所有文章及对应的评论
func getUserPostsWithComments(db *gorm.DB, userID uint) ([]Post, error) {
	var posts []Post
	// 1. 先查询该用户的所有文章
	// err := db.Where("user_id = ?", userID).Find(&posts).Error
	// if err != nil {
	// 	return nil, err
	// }

	// 2. 为每篇文章预加载评论（也可使用预加载链一次性查询）
	// 更简洁的方式：使用 Preload 嵌套预加载评论
	err := db.Model(&Post{}).Preload("Comments").Where("user_id = ?", userID).Find(&posts).Error
	if err != nil {
		return posts, err
	}
	return posts, err
}

// getPostWithMostComments 查询评论数量最多的文章
func getPostWithMostComments(db *gorm.DB) (ResTop, error) {
	var topPost ResTop
	//var postIDs []uint
	//var commentCounts []int64

	// 1. 统计每篇文章的评论数（按PostID分组计数）
	// err := db.Model(&Comment{}).
	// 	Select("post_id, post, count(*) as comment_count").
	// 	Group("post_id").
	// 	Order("comment_count DESC").
	// 	Limit(1).
	// 	Scan(&[]struct {
	// 		PostID       uint
	// 		CommentCount int64
	// 	}{}).Error
	// if err != nil {
	// 	return topPost, err
	// }

	// // 2. 若存在文章，查询评论最多的文章及其评论
	// if len(postIDs) > 0 {
	// 	err = db.Preload("Comments").Where("id = ?", postIDs[0]).First(&topPost).Error
	// } else {
	// 	// 若无评论，返回第一篇文章（或空）
	// 	err = db.Preload("Comments").First(&topPost).Error
	// }
	err := db.Model(&Comment{}).
		Select("comments.post_id, posts.title, count(*) as comment_count").
		Joins("join posts on comments.post_id = posts.id").
		Group("comments.post_id,posts.title ").
		Order("comment_count DESC").
		Limit(1).
		Scan(&ResTop{}).Error
	if err != nil {
		return topPost, err
	}
	return topPost, err
}

func main() {
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic("Database Connected Failed: " + err.Error())
	}

	// 1. 查询某个用户（如ID=1）发布的所有文章及对应的评论
	userPosts, err := getUserPostsWithComments(db, 1)
	if err != nil {
		fmt.Println("Query Failed: ", err)
	} else {
		fmt.Println("=== Posts & Comments ===")
		for _, post := range userPosts {
			fmt.Printf("Post ID: %d, Title: %s\n", post.ID, post.Title)
			fmt.Printf("Number of Comments: %d\n", len(post.Comments))
			for _, comment := range post.Comments {
				fmt.Printf("Comment ID: %d, Content: %s (Comment User ID: %d)\n", comment.ID, comment.Content, comment.UserID)
			}
			fmt.Println("---")
		}
	}

	// 2. 查询评论数量最多的文章信息
	topPost, err := getPostWithMostComments(db)
	if err != nil {
		fmt.Println("Query Failed: ", err)
	} else {
		fmt.Println("=== Most Comments Post ===")
		fmt.Printf("Post ID: %d, Title: %s, Number of Comments: %d\n", topPost.ID, topPost.Title, topPost.CommentCount)
	}

	fmt.Println("End Printing")
}
