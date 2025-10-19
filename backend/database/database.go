package database

import (
	"database/sql"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite", "./attendance.db")
	if err != nil {
		log.Fatal(err)
	}

	createTables()
	seedData()
}

func CloseDB() {
	DB.Close()
}

func createTables() {
	users := `
    CREATE TABLE IF NOT EXISTS users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        email TEXT UNIQUE NOT NULL,
        password TEXT NOT NULL,
        name TEXT NOT NULL,
        role TEXT NOT NULL,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );`

	classes := `
    CREATE TABLE IF NOT EXISTS classes (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        code TEXT UNIQUE NOT NULL,
        teacher_id INTEGER NOT NULL,
        schedule TEXT,
        location TEXT,
        latitude REAL,
        longitude REAL,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY (teacher_id) REFERENCES users(id)
    );`

	attendance := `
    CREATE TABLE IF NOT EXISTS attendance (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        student_id INTEGER NOT NULL,
        class_id INTEGER NOT NULL,
        date TEXT NOT NULL,
        status TEXT NOT NULL,
        check_in_time DATETIME,
        latitude REAL,
        longitude REAL,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY (student_id) REFERENCES users(id),
        FOREIGN KEY (class_id) REFERENCES classes(id),
        UNIQUE(student_id, class_id, date)
    );`

	enrollments := `
    CREATE TABLE IF NOT EXISTS enrollments (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        student_id INTEGER NOT NULL,
        class_id INTEGER NOT NULL,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY (student_id) REFERENCES users(id),
        FOREIGN KEY (class_id) REFERENCES classes(id),
        UNIQUE(student_id, class_id)
    );`

	qr_codes := `
    CREATE TABLE IF NOT EXISTS qr_codes (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        class_id INTEGER NOT NULL,
        code TEXT UNIQUE NOT NULL,
        expires_at DATETIME NOT NULL,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY (class_id) REFERENCES classes(id)
    );`

	tables := []string{users, classes, attendance, enrollments, qr_codes}
	for _, table := range tables {
		_, err := DB.Exec(table)
		if err != nil {
			log.Fatal(err)
		}
	}
}

func seedData() {
	// Check if data already exists
	var count int
	DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count > 0 {
		return
	}

	// Hash passwords properly
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	teacherHash, _ := bcrypt.GenerateFromPassword([]byte("teacher123"), bcrypt.DefaultCost)
	studentHash, _ := bcrypt.GenerateFromPassword([]byte("student123"), bcrypt.DefaultCost)

	// Seed users
	DB.Exec(`INSERT INTO users (email, password, name, role) VALUES (?, ?, ?, ?)`,
		"admin@school.com", string(adminHash), "Admin User", "admin")

	DB.Exec(`INSERT INTO users (email, password, name, role) VALUES (?, ?, ?, ?)`,
		"teacher@school.com", string(teacherHash), "John Teacher", "teacher")

	DB.Exec(`INSERT INTO users (email, password, name, role) VALUES (?, ?, ?, ?)`,
		"student@school.com", string(studentHash), "Jane Student", "student")

	// Seed some sample classes
	DB.Exec(`INSERT INTO classes (name, code, teacher_id, schedule, location, latitude, longitude) VALUES 
        ('Mathematics 101', 'MATH101', 2, 'Mon-Wed-Fri 10:00 AM', 'Room 101', 13.0827, 80.2707),
        ('Physics 201', 'PHY201', 2, 'Tue-Thu 2:00 PM', 'Lab 3', 13.0827, 80.2707),
        ('Computer Science', 'CS301', 2, 'Mon-Wed 3:00 PM', 'Computer Lab', 13.0827, 80.2707)`)

	// Enroll student in classes
	DB.Exec(`INSERT INTO enrollments (student_id, class_id) VALUES (3, 1), (3, 2), (3, 3)`)

	// Add some sample attendance
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	DB.Exec(`INSERT INTO attendance (student_id, class_id, date, status, check_in_time) VALUES 
        (3, 1, ?, 'present', ?),
        (3, 2, ?, 'present', ?),
        (3, 1, ?, 'present', ?)`,
		today, time.Now(), today, time.Now(), yesterday, time.Now().AddDate(0, 0, -1))

	log.Println("Database seeded with demo data")
}
