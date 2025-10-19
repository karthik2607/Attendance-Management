package handlers

import (
	"attendance-system/config"
	"attendance-system/database"
	"attendance-system/middleware"
	"attendance-system/models"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	"github.com/skip2/go-qrcode"
	"golang.org/x/crypto/bcrypt"
)

// Login handles user authentication
func Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	var user models.User
	err := database.DB.QueryRow(
		"SELECT id, email, password, name, role FROM users WHERE email = ?",
		req.Email,
	).Scan(&user.ID, &user.Email, &user.Password, &user.Name, &user.Role)

	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	claims := &middleware.Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(config.JWTSecret))
	if err != nil {
		http.Error(w, "Error generating token", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"token": tokenString,
		"user": map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
			"role":  user.Role,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Register handles user registration
func Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Error processing password", http.StatusInternalServerError)
		return
	}

	result, err := database.DB.Exec(
		"INSERT INTO users (email, password, name, role) VALUES (?, ?, ?, ?)",
		req.Email, string(hashedPassword), req.Name, req.Role,
	)

	if err != nil {
		http.Error(w, "Email already exists", http.StatusConflict)
		return
	}

	userID, _ := result.LastInsertId()

	response := map[string]interface{}{
		"id":      userID,
		"email":   req.Email,
		"name":    req.Name,
		"role":    req.Role,
		"message": "User registered successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// GetCurrentUser returns the current authenticated user
func GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)

	var userData models.User
	err := database.DB.QueryRow(
		"SELECT id, email, name, role, created_at FROM users WHERE id = ?",
		user.UserID,
	).Scan(&userData.ID, &userData.Email, &userData.Name, &userData.Role, &userData.CreatedAt)

	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(userData)
}

// GetAllUsers returns all users (admin only)
func GetAllUsers(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user.Role != "admin" {
		http.Error(w, "Unauthorized", http.StatusForbidden)
		return
	}

	rows, err := database.DB.Query("SELECT id, email, name, role, created_at FROM users ORDER BY created_at DESC")
	if err != nil {
		http.Error(w, "Error fetching users", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		rows.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.CreatedAt)
		users = append(users, u)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// UpdateUser updates user information
func UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	var req models.User
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(
		"UPDATE users SET name = ?, email = ? WHERE id = ?",
		req.Name, req.Email, userID,
	)

	if err != nil {
		http.Error(w, "Error updating user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "User updated successfully"})
}

// GetClasses returns all classes
func GetClasses(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)

	var rows *sql.Rows
	var err error

	if user.Role == "teacher" {
		rows, err = database.DB.Query(`
            SELECT c.id, c.name, c.code, c.teacher_id, u.name, c.schedule, c.location, c.latitude, c.longitude, c.created_at 
            FROM classes c
            JOIN users u ON c.teacher_id = u.id
            WHERE c.teacher_id = ?
            ORDER BY c.created_at DESC`, user.UserID)
	} else if user.Role == "student" {
		rows, err = database.DB.Query(`
            SELECT c.id, c.name, c.code, c.teacher_id, u.name, c.schedule, c.location, c.latitude, c.longitude, c.created_at 
            FROM classes c
            JOIN users u ON c.teacher_id = u.id
            JOIN enrollments e ON c.id = e.class_id
            WHERE e.student_id = ?
            ORDER BY c.created_at DESC`, user.UserID)
	} else {
		rows, err = database.DB.Query(`
            SELECT c.id, c.name, c.code, c.teacher_id, u.name, c.schedule, c.location, c.latitude, c.longitude, c.created_at 
            FROM classes c
            JOIN users u ON c.teacher_id = u.id
            ORDER BY c.created_at DESC`)
	}

	if err != nil {
		http.Error(w, "Error fetching classes", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var classes []models.Class
	for rows.Next() {
		var c models.Class
		rows.Scan(&c.ID, &c.Name, &c.Code, &c.TeacherID, &c.TeacherName, &c.Schedule, &c.Location, &c.Latitude, &c.Longitude, &c.CreatedAt)
		classes = append(classes, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(classes)
}

// CreateClass creates a new class
func CreateClass(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user.Role != "teacher" && user.Role != "admin" {
		http.Error(w, "Unauthorized", http.StatusForbidden)
		return
	}

	var class models.Class
	if err := json.NewDecoder(r.Body).Decode(&class); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	class.TeacherID = user.UserID

	result, err := database.DB.Exec(
		"INSERT INTO classes (name, code, teacher_id, schedule, location, latitude, longitude) VALUES (?, ?, ?, ?, ?, ?, ?)",
		class.Name, class.Code, class.TeacherID, class.Schedule, class.Location, class.Latitude, class.Longitude,
	)

	if err != nil {
		http.Error(w, "Error creating class", http.StatusInternalServerError)
		return
	}

	classID, _ := result.LastInsertId()
	class.ID = int(classID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(class)
}

// GetClass returns a single class
func GetClass(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	classID := vars["id"]

	var class models.Class
	err := database.DB.QueryRow(`
        SELECT c.id, c.name, c.code, c.teacher_id, u.name, c.schedule, c.location, c.latitude, c.longitude, c.created_at 
        FROM classes c
        JOIN users u ON c.teacher_id = u.id
        WHERE c.id = ?`, classID).Scan(
		&class.ID, &class.Name, &class.Code, &class.TeacherID, &class.TeacherName,
		&class.Schedule, &class.Location, &class.Latitude, &class.Longitude, &class.CreatedAt,
	)

	if err != nil {
		http.Error(w, "Class not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(class)
}

// UpdateClass updates a class
func UpdateClass(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	classID := vars["id"]

	var class models.Class
	if err := json.NewDecoder(r.Body).Decode(&class); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(
		"UPDATE classes SET name = ?, schedule = ?, location = ?, latitude = ?, longitude = ? WHERE id = ?",
		class.Name, class.Schedule, class.Location, class.Latitude, class.Longitude, classID,
	)

	if err != nil {
		http.Error(w, "Error updating class", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Class updated successfully"})
}

// DeleteClass deletes a class
func DeleteClass(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	classID := vars["id"]

	_, err := database.DB.Exec("DELETE FROM classes WHERE id = ?", classID)
	if err != nil {
		http.Error(w, "Error deleting class", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Class deleted successfully"})
}

// MarkAttendance marks attendance for a student
func MarkAttendance(w http.ResponseWriter, r *http.Request) {
	var req models.MarkAttendanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	today := time.Now().Format("2006-01-02")

	// Verify location if coordinates are provided
	if req.Latitude != 0 && req.Longitude != 0 {
		var classLat, classLon float64
		err := database.DB.QueryRow("SELECT latitude, longitude FROM classes WHERE id = ?", req.ClassID).Scan(&classLat, &classLon)
		if err == nil && !verifyLocation(req.Latitude, req.Longitude, classLat, classLon, 0.1) {
			http.Error(w, "Location verification failed", http.StatusBadRequest)
			return
		}
	}

	_, err := database.DB.Exec(`
        INSERT INTO attendance (student_id, class_id, date, status, check_in_time, latitude, longitude)
        VALUES (?, ?, ?, ?, ?, ?, ?)
        ON CONFLICT(student_id, class_id, date) DO UPDATE SET 
        status = excluded.status, check_in_time = excluded.check_in_time, 
        latitude = excluded.latitude, longitude = excluded.longitude`,
		req.StudentID, req.ClassID, today, req.Status, time.Now(), req.Latitude, req.Longitude,
	)

	if err != nil {
		http.Error(w, "Error marking attendance", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Attendance marked successfully"})
}

// GenerateQRCode generates a QR code for a class
func GenerateQRCode(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	classID := vars["classId"]

	// Generate random code
	b := make([]byte, 16)
	rand.Read(b)
	code := hex.EncodeToString(b)

	expiresAt := time.Now().Add(5 * time.Minute)

	_, err := database.DB.Exec(
		"INSERT INTO qr_codes (class_id, code, expires_at) VALUES (?, ?, ?)",
		classID, code, expiresAt,
	)

	if err != nil {
		http.Error(w, "Error generating QR code", http.StatusInternalServerError)
		return
	}

	qrData := fmt.Sprintf("ATTEND:%s:%s", classID, code)
	png, err := qrcode.Encode(qrData, qrcode.Medium, 256)
	if err != nil {
		http.Error(w, "Error encoding QR code", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Write(png)
}

// ScanQRCode processes QR code scan
func ScanQRCode(w http.ResponseWriter, r *http.Request) {
	var req models.QRScanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Parse QR code (format: ATTEND:classID:code)
	var classID int
	var code string
	fmt.Sscanf(req.QRCode, "ATTEND:%d:%s", &classID, &code)

	// Verify QR code
	var expiresAt time.Time
	err := database.DB.QueryRow(
		"SELECT expires_at FROM qr_codes WHERE class_id = ? AND code = ?",
		classID, code,
	).Scan(&expiresAt)

	if err != nil || time.Now().After(expiresAt) {
		http.Error(w, "Invalid or expired QR code", http.StatusBadRequest)
		return
	}

	// Mark attendance
	today := time.Now().Format("2006-01-02")
	_, err = database.DB.Exec(`
        INSERT INTO attendance (student_id, class_id, date, status, check_in_time, latitude, longitude)
        VALUES (?, ?, ?, 'present', ?, ?, ?)
        ON CONFLICT(student_id, class_id, date) DO UPDATE SET 
        status = 'present', check_in_time = ?, latitude = ?, longitude = ?`,
		req.StudentID, classID, today, time.Now(), req.Latitude, req.Longitude,
		time.Now(), req.Latitude, req.Longitude,
	)

	if err != nil {
		http.Error(w, "Error marking attendance", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Attendance marked via QR scan"})
}

// GetAttendance returns attendance records
func GetAttendance(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	classID := r.URL.Query().Get("class_id")
	date := r.URL.Query().Get("date")

	var rows *sql.Rows
	var err error

	query := `
        SELECT a.id, a.student_id, u.name, a.class_id, c.name, a.date, a.status, a.check_in_time, a.latitude, a.longitude, a.created_at
        FROM attendance a
        
		JOIN users u ON a.student_id = u.id
        JOIN classes c ON a.class_id = c.id
        WHERE 1=1`

	args := []interface{}{}

	if classID != "" {
		query += " AND a.class_id = ?"
		args = append(args, classID)
	}

	if date != "" {
		query += " AND a.date = ?"
		args = append(args, date)
	}

	if user.Role == "student" {
		query += " AND a.student_id = ?"
		args = append(args, user.UserID)
	} else if user.Role == "teacher" {
		query += " AND c.teacher_id = ?"
		args = append(args, user.UserID)
	}

	query += " ORDER BY a.created_at DESC"

	rows, err = database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, "Error fetching attendance", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var attendanceList []models.Attendance
	for rows.Next() {
		var a models.Attendance
		rows.Scan(&a.ID, &a.StudentID, &a.StudentName, &a.ClassID, &a.ClassName, &a.Date, &a.Status, &a.CheckInTime, &a.Latitude, &a.Longitude, &a.CreatedAt)
		attendanceList = append(attendanceList, a)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(attendanceList)
}

// GetAttendanceReport generates attendance report
func GetAttendanceReport(w http.ResponseWriter, r *http.Request) {
	studentID := r.URL.Query().Get("student_id")
	classID := r.URL.Query().Get("class_id")
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")

	query := `
        SELECT a.id, a.student_id, u.name, a.class_id, c.name, a.date, a.status, a.check_in_time
        FROM attendance a
        JOIN users u ON a.student_id = u.id
        JOIN classes c ON a.class_id = c.id
        WHERE 1=1`

	args := []interface{}{}

	if studentID != "" {
		query += " AND a.student_id = ?"
		args = append(args, studentID)
	}

	if classID != "" {
		query += " AND a.class_id = ?"
		args = append(args, classID)
	}

	if startDate != "" {
		query += " AND a.date >= ?"
		args = append(args, startDate)
	}

	if endDate != "" {
		query += " AND a.date <= ?"
		args = append(args, endDate)
	}

	query += " ORDER BY a.date DESC"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, "Error generating report", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var report []models.Attendance
	for rows.Next() {
		var a models.Attendance
		rows.Scan(&a.ID, &a.StudentID, &a.StudentName, &a.ClassID, &a.ClassName, &a.Date, &a.Status, &a.CheckInTime)
		report = append(report, a)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(report)
}

// GetAttendanceStats returns attendance statistics
func GetAttendanceStats(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	studentID := r.URL.Query().Get("student_id")

	if studentID == "" && user.Role == "student" {
		studentID = strconv.Itoa(user.UserID)
	}

	var stats models.AttendanceStats

	// Get total classes
	database.DB.QueryRow(`
        SELECT COUNT(DISTINCT class_id) FROM attendance WHERE student_id = ?`, studentID).Scan(&stats.TotalClasses)

	// Get status counts
	database.DB.QueryRow(`
        SELECT COUNT(*) FROM attendance WHERE student_id = ? AND status = 'present'`, studentID).Scan(&stats.PresentCount)

	database.DB.QueryRow(`
        SELECT COUNT(*) FROM attendance WHERE student_id = ? AND status = 'absent'`, studentID).Scan(&stats.AbsentCount)

	database.DB.QueryRow(`
        SELECT COUNT(*) FROM attendance WHERE student_id = ? AND status = 'late'`, studentID).Scan(&stats.LateCount)

	total := stats.PresentCount + stats.AbsentCount + stats.LateCount
	if total > 0 {
		stats.AttendanceRate = float64(stats.PresentCount) / float64(total) * 100
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// verifyLocation checks if coordinates are within radius (in km)
func verifyLocation(lat1, lon1, lat2, lon2, radius float64) bool {
	const earthRadius = 6371 // km

	dLat := toRadians(lat2 - lat1)
	dLon := toRadians(lon2 - lon1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(toRadians(lat1))*math.Cos(toRadians(lat2))*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	distance := earthRadius * c

	return distance <= radius
}

func toRadians(degrees float64) float64 {
	return degrees * math.Pi / 180
}
