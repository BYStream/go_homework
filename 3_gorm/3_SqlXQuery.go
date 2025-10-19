// 题目1：使用SQL扩展库进行查询
// 假设你已经使用Sqlx连接到一个数据库，并且有一个 employees 表，包含字段 id 、 name 、 department 、 salary 。
// 要求 ：
// 编写Go代码，使用Sqlx查询 employees 表中所有部门为 "技术部" 的员工信息，并将结果映射到一个自定义的 Employee 结构体切片中。
// 编写Go代码，使用Sqlx查询 employees 表中工资最高的员工信息，并将结果映射到一个 Employee 结构体中。

// CREATE TABLE IF NOT EXISTS employees (
//     id INTEGER PRIMARY KEY AUTOINCREMENT,
//     name TEXT NOT NULL,
// 	department TEXT NOT NULL,
//     salary INTEGER,
//     create_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP
// );
// insert into employees(name, department, salary) values('Sam','技术部', 3000),('Tim','技术部', 6000),('Jack','技术部', 4000);

package main

import (
	"fmt"
	"path/filepath"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite" // SQLite 驱动
)

type Employee struct {
	ID         int
	Name       string
	Department string
	Salary     int
}

func getTechDepartmentEmployees(db *sqlx.DB) ([]Employee, error) {
	var employees []Employee
	err := db.Select(&employees, "SELECT id, name, department, salary FROM employees WHERE department = ?", "技术部")
	return employees, err
}

func getTopSalaryEmployee(db *sqlx.DB) ([]Employee, error) {
	var employee []Employee
	err := db.Select(&employee, "SELECT id, name, department, salary FROM employees ORDER BY salary DESC LIMIT 1")
	return employee, err
}

func main() {
	dbPath := filepath.Join(".", "test.db")
	db, err := sqlx.Connect("sqlite", fmt.Sprintf("file:%s", dbPath))
	if err != nil {
		fmt.Println("Database Connected Failed: ", err)
		return
	}
	defer db.Close()

	techEmployees, err := getTechDepartmentEmployees(db)
	if err != nil {
		fmt.Println("Query Failed: ", err)
	} else {
		fmt.Println("Tech Employees：")
		for _, emp := range techEmployees {
			fmt.Printf("ID: %d, Name: %s, Department: %s, salary: %d\n",
				emp.ID, emp.Name, emp.Department, emp.Salary)
		}
	}

	topEmployees, err := getTopSalaryEmployee(db)
	if err != nil {
		fmt.Println("Query Failed: ", err)
	} else {
		fmt.Println("Top Salary Employee：")
		for _, emp := range topEmployees {
			fmt.Printf("ID: %d, Name: %s, Department: %s, salary: %d\n",
				emp.ID, emp.Name, emp.Department, emp.Salary)
		}
	}
	fmt.Println("End Printing")
}
