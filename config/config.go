package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "./library.db")
	if err != nil {
		log.Fatalf("无法连接到数据库: %v", err)
	}

	// 创建图书表
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS books (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			author TEXT NOT NULL,
			isbn TEXT NOT NULL UNIQUE,
			quantity INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		log.Fatalf("无法创建books表: %v", err)
	}

	// 创建学生表
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS students (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			student_id TEXT NOT NULL UNIQUE,
			email TEXT NOT NULL UNIQUE,
			phone TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		log.Fatalf("无法创建students表: %v", err)
	}

	// 创建借阅表
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS borrow_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			book_id INTEGER NOT NULL,
			student_id INTEGER NOT NULL,
			borrow_date DATETIME DEFAULT CURRENT_TIMESTAMP,
			return_date DATETIME,
			status TEXT NOT NULL DEFAULT 'borrowed',
			FOREIGN KEY (book_id) REFERENCES books(id),
			FOREIGN KEY (student_id) REFERENCES students(id)
		);
	`)
	if err != nil {
		log.Fatalf("无法创建borrow_records表: %v", err)
	}

	fmt.Println("数据库初始化成功")
}