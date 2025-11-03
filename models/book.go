package models

import (
	"go_web_demo/config"
	"time"
)

type Book struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	ISBN      string    `json:"isbn"`
	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
}

// 获取所有图书
func GetAllBooks() ([]Book, error) {
	rows, err := config.DB.Query("SELECT * FROM books ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var book Book
		err := rows.Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, &book.Quantity, &book.CreatedAt)
		if err != nil {
			return nil, err
		}
		books = append(books, book)
	}
	return books, nil
}

// 根据ID获取图书
func GetBookByID(id int) (Book, error) {
	var book Book
	err := config.DB.QueryRow("SELECT * FROM books WHERE id = ?", id).Scan(
		&book.ID, &book.Title, &book.Author, &book.ISBN, &book.Quantity, &book.CreatedAt)
	return book, err
}

// 创建图书
func CreateBook(book Book) (int64, error) {
	result, err := config.DB.Exec(
		"INSERT INTO books (title, author, isbn, quantity) VALUES (?, ?, ?, ?)",
		book.Title, book.Author, book.ISBN, book.Quantity)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// 更新图书
func UpdateBook(book Book) error {
	_, err := config.DB.Exec(
		"UPDATE books SET title = ?, author = ?, isbn = ?, quantity = ? WHERE id = ?",
		book.Title, book.Author, book.ISBN, book.Quantity, book.ID)
	return err
}

// 删除图书
func DeleteBook(id int) error {
	_, err := config.DB.Exec("DELETE FROM books WHERE id = ?", id)
	return err
}

// 检查图书是否存在
func BookExists(isbn string) bool {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM books WHERE isbn = ?", isbn).Scan(&count)
	return err == nil && count > 0
}

// 检查图书是否可借
func IsBookAvailable(bookID int) bool {
	// 获取图书当前数量
	var quantity int
	err := config.DB.QueryRow("SELECT quantity FROM books WHERE id = ?", bookID).Scan(&quantity)
	if err != nil || quantity <= 0 {
		return false
	}

	// 检查已借出数量
	var borrowedCount int
	err = config.DB.QueryRow(
		"SELECT COUNT(*) FROM borrow_records WHERE book_id = ? AND status = 'borrowed'",
		bookID).Scan(&borrowedCount)
	if err != nil {
		return false
	}

	return quantity > borrowedCount
}