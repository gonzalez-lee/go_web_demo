package routes

import (
	"go_web_demo/config"
	"go_web_demo/controllers"
	"net/http"
)

func SetupRouter() *http.ServeMux {
	// 初始化数据库
	config.InitDB()

	// 创建路由复用器
	mux := http.NewServeMux()

	// 设置静态文件服务
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// 主页路由
	mux.HandleFunc("/", homeHandler)

	// 图书管理路由
	mux.HandleFunc("/books", controllers.BookList)
	mux.HandleFunc("/books/detail", controllers.BookDetail)
	mux.HandleFunc("/books/create", controllers.BookCreateForm)
	mux.HandleFunc("/books/store", controllers.BookCreate)
	mux.HandleFunc("/books/edit", controllers.BookEditForm)
	mux.HandleFunc("/books/update", controllers.BookUpdate)
	mux.HandleFunc("/books/delete", controllers.BookDelete)

	// 学生管理路由
	mux.HandleFunc("/students", controllers.StudentList)
	mux.HandleFunc("/students/detail", controllers.StudentDetail)
	mux.HandleFunc("/students/create", controllers.StudentCreateForm)
	mux.HandleFunc("/students/store", controllers.StudentCreate)
	mux.HandleFunc("/students/edit", controllers.StudentEditForm)
	mux.HandleFunc("/students/update", controllers.StudentUpdate)
	mux.HandleFunc("/students/delete", controllers.StudentDelete)

	// 借阅管理路由
	mux.HandleFunc("/borrows", controllers.BorrowList)
	mux.HandleFunc("/borrows/detail", controllers.BorrowDetail)
	mux.HandleFunc("/borrows/create", controllers.BorrowCreateForm)
	mux.HandleFunc("/borrows/store", controllers.BorrowCreate)
	mux.HandleFunc("/borrows/return", controllers.BorrowReturn)
	mux.HandleFunc("/borrows/delete", controllers.BorrowDelete)

	return mux
}

// 主页处理函数
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// 重定向到图书管理页面
	http.Redirect(w, r, "/books", http.StatusSeeOther)
}