package models

import (
	"time"
)

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Name      string    `json:"name"`
	Role      string    `json:"role"` // admin, teacher, student
	CreatedAt time.Time `json:"created_at"`
}

type Class struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	TeacherID   int       `json:"teacher_id"`
	TeacherName string    `json:"teacher_name,omitempty"`
	Schedule    string    `json:"schedule"`
	Location    string    `json:"location"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	CreatedAt   time.Time `json:"created_at"`
}

type Attendance struct {
	ID          int       `json:"id"`
	StudentID   int       `json:"student_id"`
	StudentName string    `json:"student_name,omitempty"`
	ClassID     int       `json:"class_id"`
	ClassName   string    `json:"class_name,omitempty"`
	Date        string    `json:"date"`
	Status      string    `json:"status"` // present, absent, late
	CheckInTime time.Time `json:"check_in_time"`
	Latitude    float64   `json:"latitude"`
	Longitude   float64   `json:"longitude"`
	CreatedAt   time.Time `json:"created_at"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Role     string `json:"role"`
}

type MarkAttendanceRequest struct {
	ClassID   int     `json:"class_id"`
	StudentID int     `json:"student_id"`
	Status    string  `json:"status"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type QRScanRequest struct {
	QRCode    string  `json:"qr_code"`
	StudentID int     `json:"student_id"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type AttendanceStats struct {
	TotalClasses   int     `json:"total_classes"`
	PresentCount   int     `json:"present_count"`
	AbsentCount    int     `json:"absent_count"`
	LateCount      int     `json:"late_count"`
	AttendanceRate float64 `json:"attendance_rate"`
}
