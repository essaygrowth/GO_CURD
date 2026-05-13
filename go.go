# =============================================================
#  STUDENT MANAGEMENT SYSTEM – ONE‑CLICK INSTALLER
# =============================================================

# --- 0. Go to a clean location (adjust if you want another folder) ---
# ---Set-Location C:\go1stproject---

# Remove any previous broken project (optional – only if you want fresh)
Remove-Item -Recurse -Force student-management -ErrorAction SilentlyContinue

# --- 1. Create project folder and enter it ---
New-Item -ItemType Directory -Force -Path student-management | Out-Null
Set-Location student-management

# --- 2. Initialize Go module ---
go mod init student-management

# --- 3. Create folder structure ---
$folders = @('database', 'controllers', 'models', 'routes', 'static\css', 'static\js', 'templates')
foreach ($f in $folders) { New-Item -ItemType Directory -Force -Path $f | Out-Null }

# --- 4. Create .env safely (no lock, no weird characters) ---
if (Test-Path .env) { Remove-Item -Force .env }
Set-Content -Path .env -Value "DB_USER=root`nDB_PASSWORD=`nDB_HOST=127.0.0.1`nDB_PORT=3306`nDB_NAME=student_management" -Encoding ASCII

# --- 5. Write ALL source files (just copy & paste the block) ---

# database/database.go
@'
package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var DB *sql.DB

func InitDB() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("Database unreachable: %v", err)
	}

	log.Println("Database connected successfully ✅")
	createTable()
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS students (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(100) NOT NULL,
		email VARCHAR(100) NOT NULL UNIQUE,
		phone VARCHAR(20) NOT NULL,
		course VARCHAR(100) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := DB.Exec(query)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}
	log.Println("Table 'students' ready ✅")
}
'@ | Out-File -FilePath database/database.go -Encoding utf8

# models/student.go
@'
package models

import (
	"database/sql"
	"fmt"
	"student-management/database"
)

type Student struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Phone  string `json:"phone"`
	Course string `json:"course"`
}

func GetAllStudents(search string) ([]Student, error) {
	var rows *sql.Rows
	var err error

	if search != "" {
		query := "SELECT id, name, email, phone, course FROM students WHERE name LIKE ? OR email LIKE ? ORDER BY id DESC"
		searchPattern := "%" + search + "%"
		rows, err = database.DB.Query(query, searchPattern, searchPattern)
	} else {
		rows, err = database.DB.Query("SELECT id, name, email, phone, course FROM students ORDER BY id DESC")
	}
	if err != nil {
		return nil, fmt.Errorf("error fetching students: %w", err)
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Name, &s.Email, &s.Phone, &s.Course); err != nil {
			return nil, fmt.Errorf("error scanning student: %w", err)
		}
		students = append(students, s)
	}
	if students == nil {
		students = []Student{}
	}
	return students, nil
}

func GetStudentByID(id int) (Student, error) {
	var s Student
	err := database.DB.QueryRow("SELECT id, name, email, phone, course FROM students WHERE id = ?", id).
		Scan(&s.ID, &s.Name, &s.Email, &s.Phone, &s.Course)
	if err != nil {
		if err == sql.ErrNoRows {
			return s, fmt.Errorf("student not found")
		}
		return s, fmt.Errorf("error fetching student: %w", err)
	}
	return s, nil
}

func CreateStudent(s Student) (Student, error) {
	result, err := database.DB.Exec(
		"INSERT INTO students (name, email, phone, course) VALUES (?, ?, ?, ?)",
		s.Name, s.Email, s.Phone, s.Course,
	)
	if err != nil {
		return Student{}, fmt.Errorf("failed to create student: %w", err)
	}
	id, _ := result.LastInsertId()
	s.ID = int(id)
	return s, nil
}

func UpdateStudent(id int, s Student) (Student, error) {
	_, err := GetStudentByID(id)
	if err != nil {
		return Student{}, err
	}

	_, err = database.DB.Exec(
		"UPDATE students SET name=?, email=?, phone=?, course=? WHERE id=?",
		s.Name, s.Email, s.Phone, s.Course, id,
	)
	if err != nil {
		return Student{}, fmt.Errorf("failed to update student: %w", err)
	}
	s.ID = id
	return s, nil
}

func DeleteStudent(id int) error {
	_, err := GetStudentByID(id)
	if err != nil {
		return err
	}
	_, err = database.DB.Exec("DELETE FROM students WHERE id=?", id)
	if err != nil {
		return fmt.Errorf("failed to delete student: %w", err)
	}
	return nil
}
'@ | Out-File -FilePath models/student.go -Encoding utf8

# controllers/student_controller.go
@'
package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"student-management/models"
)

func RenderHome(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

func GetStudents(c *gin.Context) {
	search := c.Query("search")
	students, err := models.GetAllStudents(search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    students,
	})
}

func GetStudent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid student ID"})
		return
	}
	student, err := models.GetStudentByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": student})
}

func CreateStudent(c *gin.Context) {
	var input models.Student
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid JSON data"})
		return
	}

	if input.Name == "" || input.Email == "" || input.Phone == "" || input.Course == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "All fields are required"})
		return
	}

	student, err := models.CreateStudent(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": student})
}

func UpdateStudent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid student ID"})
		return
	}

	var input models.Student
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid JSON data"})
		return
	}

	if input.Name == "" || input.Email == "" || input.Phone == "" || input.Course == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "All fields are required"})
		return
	}

	student, err := models.UpdateStudent(id, input)
	if err != nil {
		if err.Error() == "student not found" {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": student})
}

func DeleteStudent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid student ID"})
		return
	}
	if err := models.DeleteStudent(id); err != nil {
		if err.Error() == "student not found" {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Student deleted successfully"})
}
'@ | Out-File -FilePath controllers/student_controller.go -Encoding utf8

# routes/routes.go
@'
package routes

import (
	"github.com/gin-gonic/gin"

	"student-management/controllers"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	router.LoadHTMLGlob("templates/*")
	router.Static("/static", "./static")

	router.GET("/", controllers.RenderHome)

	api := router.Group("/api")
	{
		api.GET("/students", controllers.GetStudents)
		api.GET("/students/:id", controllers.GetStudent)
		api.POST("/students", controllers.CreateStudent)
		api.PUT("/students/:id", controllers.UpdateStudent)
		api.DELETE("/students/:id", controllers.DeleteStudent)
	}

	return router
}
'@ | Out-File -FilePath routes/routes.go -Encoding utf8

# main.go
@'
package main

import (
	"log"

	"student-management/database"
	"student-management/routes"
)

func main() {
	database.InitDB()
	router := routes.SetupRouter()
	log.Println("Server starting on http://localhost:8080 🚀")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
'@ | Out-File -FilePath main.go -Encoding utf8

# static/css/style.css
@'
:root {
    --primary: #4361ee;
    --primary-dark: #3a56d4;
    --danger: #ef476f;
    --success: #06d6a0;
    --warning: #ffd166;
    --dark: #2b2d42;
    --light: #f8f9fa;
    --gray: #6c757d;
    --border: #dee2e6;
    --radius: 12px;
}

* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

body {
    font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
    background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
    color: var(--dark);
    min-height: 100vh;
    padding: 20px;
}

.container {
    max-width: 1100px;
    margin: 0 auto;
}

header {
    text-align: center;
    margin-bottom: 30px;
    color: white;
    background: var(--primary);
    padding: 30px;
    border-radius: var(--radius);
    box-shadow: 0 4px 20px rgba(67,97,238,0.3);
}
header h1 {
    font-size: 2rem;
    margin-bottom: 5px;
}
header p {
    opacity: 0.9;
}

.card {
    background: white;
    border-radius: var(--radius);
    padding: 30px;
    margin-bottom: 30px;
    box-shadow: 0 10px 30px rgba(0,0,0,0.05);
}

.form-card h2 {
    margin-bottom: 20px;
    color: var(--dark);
}

.form-group {
    margin-bottom: 18px;
}
.form-group label {
    display: block;
    margin-bottom: 6px;
    font-weight: 600;
    color: var(--dark);
}
.form-group input {
    width: 100%;
    padding: 12px 15px;
    border: 2px solid var(--border);
    border-radius: 8px;
    font-size: 1rem;
    transition: border 0.2s;
}
.form-group input:focus {
    outline: none;
    border-color: var(--primary);
    box-shadow: 0 0 0 3px rgba(67,97,238,0.15);
}

.form-actions {
    display: flex;
    gap: 10px;
    margin-top: 20px;
}

.btn {
    padding: 12px 24px;
    border: none;
    border-radius: 8px;
    font-size: 1rem;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
    display: inline-flex;
    align-items: center;
    justify-content: center;
}
.btn-primary {
    background: var(--primary);
    color: white;
}
.btn-primary:hover {
    background: var(--primary-dark);
    transform: translateY(-2px);
}
.btn-secondary {
    background: var(--gray);
    color: white;
}
.btn-secondary:hover {
    background: #5a6268;
}
.btn-danger {
    background: var(--danger);
    color: white;
}
.btn-danger:hover {
    background: #d93e65;
}
.btn-edit {
    background: var(--warning);
    color: var(--dark);
    padding: 8px 14px;
    margin-right: 5px;
}
.btn-delete {
    background: var(--danger);
    color: white;
    padding: 8px 14px;
}

.hidden {
    display: none !important;
}

.search-bar {
    margin-bottom: 20px;
}
.search-bar input {
    width: 100%;
    padding: 12px 20px;
    border: 2px solid var(--border);
    border-radius: 30px;
    font-size: 1rem;
    background: var(--light);
    transition: all 0.2s;
}
.search-bar input:focus {
    outline: none;
    border-color: var(--primary);
    background: white;
}

.loading {
    text-align: center;
    padding: 20px;
    font-size: 1.2rem;
    color: var(--primary);
}

.table-responsive {
    overflow-x: auto;
}

table {
    width: 100%;
    border-collapse: collapse;
    white-space: nowrap;
}

table th {
    background: var(--primary);
    color: white;
    padding: 14px 15px;
    text-align: left;
    font-weight: 600;
}
table td {
    padding: 12px 15px;
    border-bottom: 1px solid var(--border);
}
table tbody tr:hover {
    background: #f1f3ff;
}

.no-data {
    text-align: center;
    padding: 30px;
    color: var(--gray);
    font-size: 1.1rem;
}

.notification {
    padding: 15px 20px;
    border-radius: 8px;
    margin-bottom: 20px;
    font-weight: 600;
    animation: slideDown 0.3s ease;
}
.notification.success {
    background: #d4edda;
    color: #155724;
    border: 1px solid #c3e6cb;
}
.notification.error {
    background: #f8d7da;
    color: #721c24;
    border: 1px solid #f5c6cb;
}

@keyframes slideDown {
    from { transform: translateY(-20px); opacity: 0; }
    to { transform: translateY(0); opacity: 1; }
}

.modal {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background: rgba(0,0,0,0.5);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 1000;
}
.modal-content {
    background: white;
    padding: 30px;
    border-radius: var(--radius);
    text-align: center;
    width: 90%;
    max-width: 400px;
}
.modal-actions {
    margin-top: 20px;
    display: flex;
    justify-content: center;
    gap: 10px;
}

@media (max-width: 600px) {
    .btn {
        padding: 10px 18px;
    }
    .form-actions {
        flex-direction: column;
    }
    table {
        font-size: 0.9rem;
    }
}
'@ | Out-File -FilePath static/css/style.css -Encoding utf8

# static/js/app.js
@'
const form = document.getElementById('student-form');
const formTitle = document.getElementById('form-title');
const studentIdInput = document.getElementById('student-id');
const nameInput = document.getElementById('name');
const emailInput = document.getElementById('email');
const phoneInput = document.getElementById('phone');
const courseInput = document.getElementById('course');
const submitBtn = document.getElementById('submit-btn');
const cancelBtn = document.getElementById('cancel-btn');
const searchInput = document.getElementById('search');
const tableBody = document.getElementById('table-body');
const loadingDiv = document.getElementById('loading');
const noDataDiv = document.getElementById('no-data');
const notification = document.getElementById('notification');

const deleteModal = document.getElementById('delete-modal');
const confirmDeleteBtn = document.getElementById('confirm-delete');
const cancelDeleteBtn = document.getElementById('cancel-delete');

let studentToDelete = null;

function showNotification(message, type = 'success') {
  notification.textContent = message;
  notification.className = `notification ${type}`;
  notification.classList.remove('hidden');
  setTimeout(() => {
    notification.classList.add('hidden');
  }, 4000);
}

function setLoading(loading) {
  if (loading) {
    loadingDiv.classList.remove('hidden');
    tableBody.innerHTML = '';
  } else {
    loadingDiv.classList.add('hidden');
  }
}

function resetForm() {
  form.reset();
  studentIdInput.value = '';
  formTitle.textContent = 'Add New Student';
  submitBtn.textContent = 'Add Student';
  cancelBtn.classList.add('hidden');
}

async function fetchStudents(search = '') {
  setLoading(true);
  try {
    let url = '/api/students';
    if (search) {
      url += `?search=${encodeURIComponent(search)}`;
    }
    const response = await fetch(url);
    const result = await response.json();

    if (result.success) {
      renderTable(result.data);
    } else {
      showNotification(result.message || 'Failed to load students', 'error');
    }
  } catch (error) {
    showNotification('Network error: Unable to connect to server', 'error');
  } finally {
    setLoading(false);
  }
}

function renderTable(students) {
  tableBody.innerHTML = '';
  if (!students || students.length === 0) {
    noDataDiv.classList.remove('hidden');
    return;
  }
  noDataDiv.classList.add('hidden');

  students.forEach(student => {
    const row = document.createElement('tr');
    row.innerHTML = `
      <td>${student.id}</td>
      <td>${escapeHTML(student.name)}</td>
      <td>${escapeHTML(student.email)}</td>
      <td>${escapeHTML(student.phone)}</td>
      <td>${escapeHTML(student.course)}</td>
      <td>
        <button class="btn btn-edit" onclick="editStudent(${student.id})">✏️ Edit</button>
        <button class="btn btn-delete" onclick="confirmDelete(${student.id})">🗑️ Delete</button>
      </td>
    `;
    tableBody.appendChild(row);
  });
}

function escapeHTML(str) {
  return str.replace(/[&<>"']/g, function(m) {
    const esc = { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' };
    return esc[m];
  });
}

function validateForm() {
  let valid = true;
  [nameInput, emailInput, phoneInput, courseInput].forEach(input => {
    input.style.borderColor = 'var(--border)';
  });

  if (!nameInput.value.trim()) {
    nameInput.style.borderColor = 'red';
    valid = false;
  }
  if (!emailInput.value.trim() || !isValidEmail(emailInput.value)) {
    emailInput.style.borderColor = 'red';
    valid = false;
  }
  if (!phoneInput.value.trim()) {
    phoneInput.style.borderColor = 'red';
    valid = false;
  }
  if (!courseInput.value.trim()) {
    courseInput.style.borderColor = 'red';
    valid = false;
  }
  return valid;
}

function isValidEmail(email) {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email);
}

form.addEventListener('submit', async (e) => {
  e.preventDefault();

  if (!validateForm()) {
    showNotification('Please fill in all required fields correctly.', 'error');
    return;
  }

  const studentData = {
    name: nameInput.value.trim(),
    email: emailInput.value.trim(),
    phone: phoneInput.value.trim(),
    course: courseInput.value.trim()
  };

  const id = studentIdInput.value;
  let url = '/api/students';
  let method = 'POST';

  if (id) {
    url = `/api/students/${id}`;
    method = 'PUT';
  }

  try {
    const response = await fetch(url, {
      method: method,
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(studentData)
    });
    const result = await response.json();

    if (result.success) {
      showNotification(id ? 'Student updated successfully!' : 'Student added successfully!');
      resetForm();
      fetchStudents(searchInput.value);
    } else {
      showNotification(result.message || 'Operation failed', 'error');
    }
  } catch (error) {
    showNotification('Network error', 'error');
  }
});

cancelBtn.addEventListener('click', resetForm);

async function editStudent(id) {
  try {
    const response = await fetch(`/api/students/${id}`);
    const result = await response.json();
    if (result.success) {
      const student = result.data;
      studentIdInput.value = student.id;
      nameInput.value = student.name;
      emailInput.value = student.email;
      phoneInput.value = student.phone;
      courseInput.value = student.course;
      formTitle.textContent = 'Edit Student';
      submitBtn.textContent = 'Update Student';
      cancelBtn.classList.remove('hidden');
      window.scrollTo({ top: 0, behavior: 'smooth' });
    } else {
      showNotification('Student not found', 'error');
    }
  } catch (error) {
    showNotification('Error loading student data', 'error');
  }
}

function confirmDelete(id) {
  studentToDelete = id;
  deleteModal.classList.remove('hidden');
}

confirmDeleteBtn.addEventListener('click', async () => {
  if (!studentToDelete) return;
  try {
    const response = await fetch(`/api/students/${studentToDelete}`, {
      method: 'DELETE'
    });
    const result = await response.json();
    if (result.success) {
      showNotification('Student deleted successfully!');
      fetchStudents(searchInput.value);
    } else {
      showNotification(result.message || 'Delete failed', 'error');
    }
  } catch (error) {
    showNotification('Network error', 'error');
  } finally {
    deleteModal.classList.add('hidden');
    studentToDelete = null;
  }
});

cancelDeleteBtn.addEventListener('click', () => {
  deleteModal.classList.add('hidden');
  studentToDelete = null;
});

window.addEventListener('click', (e) => {
  if (e.target === deleteModal) {
    deleteModal.classList.add('hidden');
    studentToDelete = null;
  }
});

let debounceTimer;
searchInput.addEventListener('input', () => {
  clearTimeout(debounceTimer);
  debounceTimer = setTimeout(() => {
    fetchStudents(searchInput.value);
  }, 300);
});

fetchStudents();
'@ | Out-File -FilePath static/js/app.js -Encoding utf8

# templates/index.html
@'
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Student Management System</title>
    <link rel="stylesheet" href="/static/css/style.css">
</head>
<body>
    <div class="container">
        <header>
            <h1>🎓 Student Management System</h1>
            <p>Manage students with ease</p>
        </header>

        <div id="notification" class="notification hidden"></div>

        <div class="card form-card">
            <h2 id="form-title">Add New Student</h2>
            <form id="student-form">
                <input type="hidden" id="student-id">
                <div class="form-group">
                    <label for="name">Full Name *</label>
                    <input type="text" id="name" placeholder="John Doe" required>
                </div>
                <div class="form-group">
                    <label for="email">Email *</label>
                    <input type="email" id="email" placeholder="john@example.com" required>
                </div>
                <div class="form-group">
                    <label for="phone">Phone *</label>
                    <input type="tel" id="phone" placeholder="+1234567890" required>
                </div>
                <div class="form-group">
                    <label for="course">Course *</label>
                    <input type="text" id="course" placeholder="Computer Science" required>
                </div>
                <div class="form-actions">
                    <button type="submit" id="submit-btn" class="btn btn-primary">Add Student</button>
                    <button type="button" id="cancel-btn" class="btn btn-secondary hidden">Cancel</button>
                </div>
            </form>
        </div>

        <div class="card">
            <div class="search-bar">
                <input type="text" id="search" placeholder="Search by name or email...">
            </div>
            <div id="loading" class="loading hidden">⏳ Loading...</div>
            <div class="table-responsive">
                <table id="students-table">
                    <thead>
                        <tr>
                            <th>ID</th>
                            <th>Name</th>
                            <th>Email</th>
                            <th>Phone</th>
                            <th>Course</th>
                            <th>Actions</th>
                        </tr>
                    </thead>
                    <tbody id="table-body">
                    </tbody>
                </table>
            </div>
            <div id="no-data" class="no-data hidden">No students found. Add one above! 🧑‍🎓</div>
        </div>
    </div>

    <div id="delete-modal" class="modal hidden">
        <div class="modal-content">
            <h3>Confirm Deletion</h3>
            <p>Are you sure you want to delete this student?</p>
            <div class="modal-actions">
                <button id="confirm-delete" class="btn btn-danger">Yes, Delete</button>
                <button id="cancel-delete" class="btn btn-secondary">Cancel</button>
            </div>
        </div>
    </div>

    <script src="/static/js/app.js"></script>
</body>
</html>
'@ | Out-File -FilePath templates/index.html -Encoding utf8

Write-Host "✅ All project files created." -ForegroundColor Green

# --- 6. Create MySQL database + table (automatic with XAMPP) ---
$mysqlExe = "C:\xampp\mysql\bin\mysql.exe"
if (Test-Path $mysqlExe) {
    Write-Host "🔧 Creating database 'student_management' in MySQL..." -ForegroundColor Cyan
    $sql = "CREATE DATABASE IF NOT EXISTS student_management; USE student_management; CREATE TABLE IF NOT EXISTS students (
        id INT AUTO_INCREMENT PRIMARY KEY,
        name VARCHAR(100) NOT NULL,
        email VARCHAR(100) NOT NULL UNIQUE,
        phone VARCHAR(20) NOT NULL,
        course VARCHAR(100) NOT NULL,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;"
    $sql | & $mysqlExe -u root 2>$null
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✅ Database and table ready." -ForegroundColor Green
    } else {
        Write-Host "⚠️  MySQL command failed. Please create the database manually (see instructions above)." -ForegroundColor Yellow
    }
} else {
    Write-Host "⚠️  XAMPP MySQL not found at $mysqlExe. Please create the database manually." -ForegroundColor Yellow
}

# --- 7. Download Go dependencies ---
Write-Host "📦 Downloading Go modules..." -ForegroundColor Cyan
go env -w GOPROXY=https://goproxy.io,direct
go mod tidy

# --- 8. Start the server ---
Write-Host "🚀 Starting the server..." -ForegroundColor Cyan
go run main.go



cd student-management
go run main.go
