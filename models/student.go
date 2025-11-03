package models

import (
	"go_web_demo/config"
	"time"
)

type Student struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	StudentID string    `json:"student_id"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	CreatedAt time.Time `json:"created_at"`
}

// 获取所有学生
func GetAllStudents() ([]Student, error) {
	rows, err := config.DB.Query("SELECT * FROM students ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var student Student
		err := rows.Scan(&student.ID, &student.Name, &student.StudentID, &student.Email, &student.Phone, &student.CreatedAt)
		if err != nil {
			return nil, err
		}
		students = append(students, student)
	}
	return students, nil
}

// 根据ID获取学生
func GetStudentByID(id int) (Student, error) {
	var student Student
	err := config.DB.QueryRow("SELECT * FROM students WHERE id = ?", id).Scan(
		&student.ID, &student.Name, &student.StudentID, &student.Email, &student.Phone, &student.CreatedAt)
	return student, err
}

// 创建学生
func CreateStudent(student Student) (int64, error) {
	result, err := config.DB.Exec(
		"INSERT INTO students (name, student_id, email, phone) VALUES (?, ?, ?, ?)",
		student.Name, student.StudentID, student.Email, student.Phone)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// 更新学生
func UpdateStudent(student Student) error {
	_, err := config.DB.Exec(
		"UPDATE students SET name = ?, student_id = ?, email = ?, phone = ? WHERE id = ?",
		student.Name, student.StudentID, student.Email, student.Phone, student.ID)
	return err
}

// 删除学生
func DeleteStudent(id int) error {
	_, err := config.DB.Exec("DELETE FROM students WHERE id = ?", id)
	return err
}

// 检查学生是否存在
func StudentExists(studentID string) bool {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM students WHERE student_id = ?", studentID).Scan(&count)
	return err == nil && count > 0
}

// 检查邮箱是否存在
func EmailExists(email string) bool {
	var count int
	err := config.DB.QueryRow("SELECT COUNT(*) FROM students WHERE email = ?", email).Scan(&count)
	return err == nil && count > 0
}