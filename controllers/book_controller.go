package controllers

import (
	"fmt"
	"go_web_demo/models"
	"net/http"
	"strconv"
	"text/template"
)

var bookTemplates = template.Must(template.ParseGlob("templates/books/*.html"))

// 图书列表
func BookList(w http.ResponseWriter, r *http.Request) {
	books, err := models.GetAllBooks()
	if err != nil {
		http.Error(w, "获取图书列表失败", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title string
		Books []models.Book
	}{
		Title: "图书管理",
		Books: books,
	}
	bookTemplates.ExecuteTemplate(w, "list.html", data)
}

// 图书详情
func BookDetail(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "无效的图书ID", http.StatusBadRequest)
		return
	}
	book, err := models.GetBookByID(id)
	if err != nil {
		http.Error(w, "获取图书详情失败", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title string
		Book  models.Book
	}{
		Title: "图书详情",
		Book:  book,
	}
	bookTemplates.ExecuteTemplate(w, "detail.html", data)
}

// 显示创建图书表单
func BookCreateForm(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Title string
		Book  models.Book
	}{
		Title: "创建图书",
	}
	bookTemplates.ExecuteTemplate(w, "form.html", data)
}

// 创建图书
func BookCreate(w http.ResponseWriter, r *http.Request) {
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

	// 验证ISBN是否已存在
	isbn := r.Form.Get("isbn")
	if models.BookExists(isbn) {
		// ISBN已存在，返回错误信息
		data := struct {
			Title  string
			Book   models.Book
			Errors map[string]string
		}{}
		// 重新填充表单数据
		book := models.Book{
			Title:    r.Form.Get("title"),
			Author:   r.Form.Get("author"),
			ISBN:     isbn,
			Quantity: 1,
		}
		data.Title = "创建图书"
		data.Book = book
		data.Errors = make(map[string]string)
		data.Errors["isbn"] = "ISBN已存在"
		bookTemplates.ExecuteTemplate(w, "form.html", data)
		return
	}

	// 验证数量
	quantityStr := r.Form.Get("quantity")
	quantity, err := strconv.Atoi(quantityStr)
	if err != nil || quantity < 1 {
		quantity = 1
	}

	// 创建图书
	book := models.Book{
		Title:    r.Form.Get("title"),
		Author:   r.Form.Get("author"),
		ISBN:     isbn,
		Quantity: quantity,
	}
	_, err = models.CreateBook(book)
	if err != nil {
		http.Error(w, "创建图书失败", http.StatusInternalServerError)
		return
	}

	// 重定向到图书列表
	http.Redirect(w, r, "/books", http.StatusSeeOther)
}

// 显示编辑图书表单
func BookEditForm(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "无效的图书ID", http.StatusBadRequest)
		return
	}
	book, err := models.GetBookByID(id)
	if err != nil {
		http.Error(w, "获取图书详情失败", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title string
		Book  models.Book
	}{
		Title: "编辑图书",
		Book:  book,
	}
	bookTemplates.ExecuteTemplate(w, "form.html", data)
}

// 更新图书
func BookUpdate(w http.ResponseWriter, r *http.Request) {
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

	// 获取图书ID
	idStr := r.Form.Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "无效的图书ID", http.StatusBadRequest)
		return
	}

	// 获取原始图书信息
	originalBook, err := models.GetBookByID(id)
	if err != nil {
		http.Error(w, "获取图书详情失败", http.StatusInternalServerError)
		return
	}

	// 验证ISBN是否已存在（排除当前图书）
	isbn := r.Form.Get("isbn")
	if isbn != originalBook.ISBN && models.BookExists(isbn) {
		// ISBN已存在，返回错误信息
		data := struct {
			Title  string
			Book   models.Book
			Errors map[string]string
		}{}
		// 重新填充表单数据
		book := models.Book{
			ID:       id,
			Title:    r.Form.Get("title"),
			Author:   r.Form.Get("author"),
			ISBN:     isbn,
			Quantity: originalBook.Quantity,
		}
		data.Title = "编辑图书"
		data.Book = book
		data.Errors = make(map[string]string)
		data.Errors["isbn"] = "ISBN已存在"
		bookTemplates.ExecuteTemplate(w, "form.html", data)
		return
	}

	// 验证数量
	quantityStr := r.Form.Get("quantity")
	quantity, err := strconv.Atoi(quantityStr)
	if err != nil || quantity < 1 {
		quantity = originalBook.Quantity
	}

	// 更新图书
	book := models.Book{
		ID:       id,
		Title:    r.Form.Get("title"),
		Author:   r.Form.Get("author"),
		ISBN:     isbn,
		Quantity: quantity,
	}
	err = models.UpdateBook(book)
	if err != nil {
		http.Error(w, "更新图书失败", http.StatusInternalServerError)
		return
	}

	// 重定向到图书列表
	http.Redirect(w, r, "/books", http.StatusSeeOther)
}

// 删除图书
func BookDelete(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "无效的图书ID", http.StatusBadRequest)
		return
	}
	err = models.DeleteBook(id)
	if err != nil {
		http.Error(w, "删除图书失败", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/books", http.StatusSeeOther)
}