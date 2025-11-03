package controllers

import (
	"go_web_demo/models"
	"net/http"
	"strconv"
	"text/template"
)

var studentTemplates = template.Must(template.ParseGlob("templates/students/*.html"))

// 学生列表
func StudentList(w http.ResponseWriter, r *http.Request) {
	students, err := models.GetAllStudents()
	if err != nil {
		http.Error(w, "获取学生列表失败", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title    string
		Students []models.Student
	}{
		Title:    "学生管理",
		Students: students,
	}
	studentTemplates.ExecuteTemplate(w, "list.html", data)
}

// 学生详情
func StudentDetail(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "无效的学生ID", http.StatusBadRequest)
		return
	}
	student, err := models.GetStudentByID(id)
	if err != nil {
		http.Error(w, "获取学生详情失败", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title   string
		Student models.Student
	}{
		Title:   "学生详情",
		Student: student,
	}
	studentTemplates.ExecuteTemplate(w, "detail.html", data)
}

// 显示创建学生表单
func StudentCreateForm(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Title   string
		Student models.Student
	}{
		Title: "创建学生",
	}
	studentTemplates.ExecuteTemplate(w, "form.html", data)
}

// 创建学生
func StudentCreate(w http.ResponseWriter, r *http.Request) {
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

	// 验证学生ID是否已存在
	studentID := r.Form.Get("student_id")
	if models.StudentExists(studentID) {
		// 学生ID已存在，返回错误信息
		data := struct {
			Title  string
			Student models.Student
			Errors map[string]string
		}{}
		// 重新填充表单数据
		student := models.Student{
			Name:      r.Form.Get("name"),
			StudentID: studentID,
			Email:     r.Form.Get("email"),
			Phone:     r.Form.Get("phone"),
		}
		data.Title = "创建学生"
		data.Student = student
		data.Errors = make(map[string]string)
		data.Errors["student_id"] = "学生ID已存在"
		studentTemplates.ExecuteTemplate(w, "form.html", data)
		return
	}

	// 验证邮箱是否已存在
	email := r.Form.Get("email")
	if models.EmailExists(email) {
		// 邮箱已存在，返回错误信息
		data := struct {
			Title  string
			Student models.Student
			Errors map[string]string
		}{}
		// 重新填充表单数据
		student := models.Student{
			Name:      r.Form.Get("name"),
			StudentID: studentID,
			Email:     email,
			Phone:     r.Form.Get("phone"),
		}
		data.Title = "创建学生"
		data.Student = student
		data.Errors = make(map[string]string)
		data.Errors["email"] = "邮箱已存在"
		studentTemplates.ExecuteTemplate(w, "form.html", data)
		return
	}

	// 创建学生
	student := models.Student{
		Name:      r.Form.Get("name"),
		StudentID: studentID,
		Email:     email,
		Phone:     r.Form.Get("phone"),
	}
	_, err = models.CreateStudent(student)
	if err != nil {
		http.Error(w, "创建学生失败", http.StatusInternalServerError)
		return
	}

	// 重定向到学生列表
	http.Redirect(w, r, "/students", http.StatusSeeOther)
}

// 显示编辑学生表单
func StudentEditForm(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "无效的学生ID", http.StatusBadRequest)
		return
	}
	student, err := models.GetStudentByID(id)
	if err != nil {
		http.Error(w, "获取学生详情失败", http.StatusInternalServerError)
		return
	}
	data := struct {
		Title   string
		Student models.Student
	}{
		Title:   "编辑学生",
		Student: student,
	}
	studentTemplates.ExecuteTemplate(w, "form.html", data)
}

// 更新学生
func StudentUpdate(w http.ResponseWriter, r *http.Request) {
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

	// 获取学生ID
	idStr := r.Form.Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "无效的学生ID", http.StatusBadRequest)
		return
	}

	// 获取原始学生信息
	originalStudent, err := models.GetStudentByID(id)
	if err != nil {
		http.Error(w, "获取学生详情失败", http.StatusInternalServerError)
		return
	}

	// 验证学生ID是否已存在（排除当前学生）
	studentID := r.Form.Get("student_id")
	if studentID != originalStudent.StudentID && models.StudentExists(studentID) {
		// 学生ID已存在，返回错误信息
		data := struct {
			Title  string
			Student models.Student
			Errors map[string]string
		}{}
		// 重新填充表单数据
		student := models.Student{
			ID:        id,
			Name:      r.Form.Get("name"),
			StudentID: studentID,
			Email:     r.Form.Get("email"),
			Phone:     r.Form.Get("phone"),
		}
		data.Title = "编辑学生"
		data.Student = student
		data.Errors = make(map[string]string)
		data.Errors["student_id"] = "学生ID已存在"
		studentTemplates.ExecuteTemplate(w, "form.html", data)
		return
	}

	// 验证邮箱是否已存在（排除当前学生）
	email := r.Form.Get("email")
	if email != originalStudent.Email && models.EmailExists(email) {
		// 邮箱已存在，返回错误信息
		data := struct {
			Title  string
			Student models.Student
			Errors map[string]string
		}{}
		// 重新填充表单数据
		student := models.Student{
			ID:        id,
			Name:      r.Form.Get("name"),
			StudentID: studentID,
			Email:     email,
			Phone:     r.Form.Get("phone"),
		}
		data.Title = "编辑学生"
		data.Student = student
		data.Errors = make(map[string]string)
		data.Errors["email"] = "邮箱已存在"
		studentTemplates.ExecuteTemplate(w, "form.html", data)
		return
	}

	// 更新学生
	student := models.Student{
		ID:        id,
		Name:      r.Form.Get("name"),
		StudentID: studentID,
		Email:     email,
		Phone:     r.Form.Get("phone"),
	}
	err = models.UpdateStudent(student)
	if err != nil {
		http.Error(w, "更新学生失败", http.StatusInternalServerError)
		return
	}

	// 重定向到学生列表
	http.Redirect(w, r, "/students", http.StatusSeeOther)
}

// 删除学生
func StudentDelete(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "无效的学生ID", http.StatusBadRequest)
		return
	}
	err = models.DeleteStudent(id)
	if err != nil {
		http.Error(w, "删除学生失败", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/students", http.StatusSeeOther)
}