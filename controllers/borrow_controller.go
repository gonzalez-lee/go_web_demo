package controllers

import (
	"go_web_demo/models"
	"net/http"
	"strconv"
	"text/template"
	"time"
)

var borrowTemplates = template.Must(template.ParseGlob("templates/borrows/*.html"))

// 借阅记录列表
func BorrowList(w http.ResponseWriter, r *http.Request) {
	records, err := models.GetAllBorrowRecords()
	if err != nil {
		http.Error(w, "获取借阅记录失败", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title   string
		Records []models.BorrowRecord
	}{
		Title:   "借阅管理",
		Records: records,
	}
	borrowTemplates.ExecuteTemplate(w, "list.html", data)
}

// 借阅记录详情
func BorrowDetail(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "无效的借阅记录ID", http.StatusBadRequest)
		return
	}
	record, err := models.GetBorrowRecordByID(id)
	if err != nil {
		http.Error(w, "获取借阅记录详情失败", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title  string
		Record models.BorrowRecord
	}{
		Title:  "借阅记录详情",
		Record: record,
	}
	borrowTemplates.ExecuteTemplate(w, "detail.html", data)
}

// 显示创建借阅记录表单
func BorrowCreateForm(w http.ResponseWriter, r *http.Request) {
	// 获取所有可借图书
	books, err := models.GetAllBooks()
	if err != nil {
		http.Error(w, "获取图书列表失败", http.StatusInternalServerError)
		return
	}
	// 获取所有学生
	students, err := models.GetAllStudents()
	if err != nil {
		http.Error(w, "获取学生列表失败", http.StatusInternalServerError)
		return
	}
	// 过滤出可借图书
	var availableBooks []models.Book
	for _, book := range books {
		if models.IsBookAvailable(book.ID) {
			availableBooks = append(availableBooks, book)
		}
	}
	data := struct {
		Title   string
		Books   []models.Book
		Students []models.Student
		Record  models.BorrowRecord
	}{
		Title:   "创建借阅记录",
		Books:   availableBooks,
		Students: students,
	}
	borrowTemplates.ExecuteTemplate(w, "form.html", data)
}

// 创建借阅记录
func BorrowCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}

	// 解析表单
	err := r.ParseForm()
	if err != nil {
		http.Error(w, "表单解析失败", http.StatusBadRequest)
		return
	}

	// 获取表单数据
	bookIDStr := r.Form.Get("book_id")
	bookID, err := strconv.Atoi(bookIDStr)
	if err != nil {
		http.Error(w, "无效的图书ID", http.StatusBadRequest)
		return
	}

	studentIDStr := r.Form.Get("student_id")
	studentID, err := strconv.Atoi(studentIDStr)
	if err != nil {
		http.Error(w, "无效的学生ID", http.StatusBadRequest)
		return
	}

	// 检查图书是否可借
	if !models.IsBookAvailable(bookID) {
		// 图书不可借，返回错误信息
		books, err := models.GetAllBooks()
		if err != nil {
			http.Error(w, "获取图书列表失败", http.StatusInternalServerError)
			return
		}
		students, err := models.GetAllStudents()
		if err != nil {
			http.Error(w, "获取学生列表失败", http.StatusInternalServerError)
			return
		}
		var availableBooks []models.Book
		for _, book := range books {
			if models.IsBookAvailable(book.ID) {
				availableBooks = append(availableBooks, book)
			}
		}
		data := struct {
			Title    string
			Books    []models.Book
			Students []models.Student
			Record   models.BorrowRecord
			Errors   map[string]string
		}{}
		record := models.BorrowRecord{
			BookID:    bookID,
			StudentID: studentID,
		}
		data.Title = "创建借阅记录"
		data.Books = availableBooks
		data.Students = students
		data.Record = record
		data.Errors = make(map[string]string)
		data.Errors["book_id"] = "图书已被借完"
		borrowTemplates.ExecuteTemplate(w, "form.html", data)
		return
	}

	// 创建借阅记录
	record := models.BorrowRecord{
		BookID:     bookID,
		StudentID:  studentID,
		BorrowDate: time.Now(),
		Status:     "borrowed",
	}
	_, err = models.CreateBorrowRecord(record)
	if err != nil {
		http.Error(w, "创建借阅记录失败", http.StatusInternalServerError)
		return
	}

	// 重定向到借阅记录列表
	http.Redirect(w, r, "/borrows", http.StatusSeeOther)
}

// 归还图书
func BorrowReturn(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "无效的借阅记录ID", http.StatusBadRequest)
		return
	}
	err = models.ReturnBook(id)
	if err != nil {
		http.Error(w, "归还图书失败", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/borrows", http.StatusSeeOther)
}

// 删除借阅记录
func BorrowDelete(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "无效的借阅记录ID", http.StatusBadRequest)
		return
	}
	err = models.DeleteBorrowRecord(id)
	if err != nil {
		http.Error(w, "删除借阅记录失败", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/borrows", http.StatusSeeOther)
}