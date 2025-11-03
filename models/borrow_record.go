package models

import (
	"database/sql"
	"go_web_demo/config"
	"time"
)

type BorrowRecord struct {
	ID         int       `json:"id"`
	BookID     int       `json:"book_id"`
	StudentID  int       `json:"student_id"`
	BorrowDate time.Time `json:"borrow_date"`
	ReturnDate *time.Time `json:"return_date,omitempty"`
	Status     string    `json:"status"`
	Book       Book      `json:"book,omitempty"`
	Student    Student   `json:"student,omitempty"`
}

// 获取所有借阅记录
func GetAllBorrowRecords() ([]BorrowRecord, error) {
	rows, err := config.DB.Query(`
		SELECT br.*, b.title, b.author, b.isbn, s.name, s.student_id, s.email
		FROM borrow_records br
		JOIN books b ON br.book_id = b.id
		JOIN students s ON br.student_id = s.id
		ORDER BY br.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []BorrowRecord
	for rows.Next() {
		var record BorrowRecord
		var returnDate sql.NullTime
		err := rows.Scan(
			&record.ID, &record.BookID, &record.StudentID, &record.BorrowDate, &returnDate,
			&record.Status, &record.Book.Title, &record.Book.Author, &record.Book.ISBN,
			&record.Student.Name, &record.Student.StudentID, &record.Student.Email,
		)
		if err != nil {
			return nil, err
		}
		if returnDate.Valid {
			record.ReturnDate = &returnDate.Time
		}
		records = append(records, record)
	}
	return records, nil
}

// 根据ID获取借阅记录
func GetBorrowRecordByID(id int) (BorrowRecord, error) {
	var record BorrowRecord
	var returnDate sql.NullTime
	err := config.DB.QueryRow(`
		SELECT br.*, b.title, b.author, b.isbn, s.name, s.student_id, s.email
		FROM borrow_records br
		JOIN books b ON br.book_id = b.id
		JOIN students s ON br.student_id = s.id
		WHERE br.id = ?
	`, id).Scan(
		&record.ID, &record.BookID, &record.StudentID, &record.BorrowDate, &returnDate,
		&record.Status, &record.Book.Title, &record.Book.Author, &record.Book.ISBN,
		&record.Student.Name, &record.Student.StudentID, &record.Student.Email,
	)
	if err != nil {
		return record, err
	}
	if returnDate.Valid {
		record.ReturnDate = &returnDate.Time
	}
	return record, nil
}

// 创建借阅记录
func CreateBorrowRecord(record BorrowRecord) (int64, error) {
	// 开启事务
	tx, err := config.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// 创建借阅记录
	result, err := tx.Exec(
		"INSERT INTO borrow_records (book_id, student_id, borrow_date, status) VALUES (?, ?, ?, ?)",
		record.BookID, record.StudentID, record.BorrowDate, record.Status)
	if err != nil {
		return 0, err
	}
	recordID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return recordID, nil
}

// 归还图书
func ReturnBook(recordID int) error {
	// 开启事务
	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 更新借阅记录状态和归还日期
	_, err = tx.Exec(
		"UPDATE borrow_records SET return_date = ?, status = ? WHERE id = ?",
		time.Now(), "returned", recordID)
	if err != nil {
		return err
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// 获取学生的借阅记录
func GetBorrowRecordsByStudentID(studentID int) ([]BorrowRecord, error) {
	rows, err := config.DB.Query(`
		SELECT br.*, b.title, b.author, b.isbn
		FROM borrow_records br
		JOIN books b ON br.book_id = b.id
		WHERE br.student_id = ?
		ORDER BY br.id DESC
	`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []BorrowRecord
	for rows.Next() {
		var record BorrowRecord
		var returnDate sql.NullTime
		err := rows.Scan(
			&record.ID, &record.BookID, &record.StudentID, &record.BorrowDate, &returnDate,
			&record.Status, &record.Book.Title, &record.Book.Author, &record.Book.ISBN,
		)
		if err != nil {
			return nil, err
		}
		if returnDate.Valid {
			record.ReturnDate = &returnDate.Time
		}
		records = append(records, record)
	}
	return records, nil
}

// 获取图书的借阅记录
func GetBorrowRecordsByBookID(bookID int) ([]BorrowRecord, error) {
	rows, err := config.DB.Query(`
		SELECT br.*, s.name, s.student_id, s.email
		FROM borrow_records br
		JOIN students s ON br.student_id = s.id
		WHERE br.book_id = ?
		ORDER BY br.id DESC
	`, bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []BorrowRecord
	for rows.Next() {
		var record BorrowRecord
		var returnDate sql.NullTime
		err := rows.Scan(
			&record.ID, &record.BookID, &record.StudentID, &record.BorrowDate, &returnDate,
			&record.Status, &record.Student.Name, &record.Student.StudentID, &record.Student.Email,
		)
		if err != nil {
			return nil, err
		}
		if returnDate.Valid {
			record.ReturnDate = &returnDate.Time
		}
		records = append(records, record)
	}
	return records, nil
}

// 检查学生是否有未归还的图书
func HasUnreturnedBooks(studentID int) bool {
	var count int
	err := config.DB.QueryRow(
		"SELECT COUNT(*) FROM borrow_records WHERE student_id = ? AND status = 'borrowed'",
		studentID).Scan(&count)
	return err == nil && count > 0
}

// 删除借阅记录
func DeleteBorrowRecord(id int) error {
	_, err := config.DB.Exec("DELETE FROM borrow_records WHERE id = ?", id)
	return err
}