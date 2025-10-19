// 题目2：实现类型安全映射
// 假设有一个 books 表，包含字段 id 、 title 、 author 、 price 。
// 要求 ：
// 定义一个 Book 结构体，包含与 books 表对应的字段。
// 编写Go代码，使用Sqlx执行一个复杂的查询，例如查询价格大于 50 元的书籍，并将结果映射到 Book 结构体切片中，确保类型安全。

// CREATE TABLE IF NOT EXISTS books (
//     id INTEGER PRIMARY KEY AUTOINCREMENT,
//     title TEXT NOT NULL,
// 	   author TEXT NOT NULL,
//     price FLOAT(16,2),
//     create_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
// );
// insert into books(title, author, price) values('Book1','Sam', 21.6),('Book2','Tim', 61.8),('Book3','Jack', 11.1);

package main

import (
	"fmt"
	"path/filepath"

	_ "github.com/glebarez/sqlite" // SQLite 驱动
	"github.com/jmoiron/sqlx"
)

type Book struct {
	ID     int
	Title  string
	Author string
	Price  float64
}

func getBooks(db *sqlx.DB) ([]Book, error) {
	var books []Book
	err := db.Select(&books, "SELECT id, title, author, price FROM books WHERE price >= ?", 50)
	return books, err
}

func main() {
	dbPath := filepath.Join(".", "test.db")
	db, err := sqlx.Connect("sqlite", fmt.Sprintf("file:%s", dbPath))
	if err != nil {
		fmt.Println("Database Connected Failed: ", err)
		return
	}
	defer db.Close()

	books, err := getBooks(db)
	if err != nil {
		fmt.Println("Query Failed: ", err)
	} else {
		fmt.Println("Book Info：")
		for _, bk := range books {
			fmt.Printf("ID: %d, Title: %s, Author: %s, Price: %.2f\n",
				bk.ID, bk.Title, bk.Author, bk.Price)
		}
	}

	fmt.Println("End Printing")
}
