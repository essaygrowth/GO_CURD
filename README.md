# 📘 Beginner Guide: Golang + Gin + MySQL CRUD Project

### 🎓 Student Management System

Build a complete web application that allows you to **Add**, **View**, **Edit**, and **Delete** student records.

---

## 🧰 Tech Stack
______________________________________________________________________
| Layer      | Technology                                            |
|------------|-------------------------------------------------------|
| Frontend   | HTML5, CSS3, Vanilla JavaScript                       |
| Backend    | Go (Golang) + [Gin](https://github.com/gin-gonic/gin) |
| Database   | MySQL                                                 |
----------------------------------------------------------------------
---

## ✅ Features

- ✅ Add Student
- ✅ View all students in a responsive table
- ✅ Edit student details
- ✅ Delete student (with confirmation)
- ✅ Search by name or email
- ✅ Success / error notifications
- ✅ Mobile‑friendly design

---------------------------------------------------------------------------------------------------------------------------------------------------------

## 📦 Prerequisites

- **Go** 1.20+ → [Download Go](https://go.dev/dl/)
- **MySQL** (we use **XAMPP** – easiest)  
  - Download [XAMPP](https://www.apachefriends.org/)  
  - Install and start **Apache** & **MySQL**

---------------------------------------------------------------------------------------------------------------------------------------------------------

## 🚀 One‑Click Auto‑Setup (Windows / PowerShell)

This single command does **everything** – creates the project, writes all files, installs Go modules, sets up the database, and launches the server.

> ⚠️ **Before you run the script:**  
> - **Start XAMPP** and make sure **MySQL** is running (green light).  
> - Close any open `.env` tabs in VS Code.

1. **Open VS Code** and its integrated terminal (PowerShell).
2. **Navigate** to a folder where you want the project (e.g., `C:\Projects`).
3. **Paste the entire block below** and press `Enter`.



----------------------------------------------------------------------------------------------------------------------------------------------------------------
Running Again Later
If you close the terminal and want to restart the server later:

Open VS Code (or any terminal) inside the project folder student-management.

Run:
cd student-management
go run main.go
