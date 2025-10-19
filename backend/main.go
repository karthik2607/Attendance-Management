package main

import (
	"attendance-system/config"
	"attendance-system/database"
	"attendance-system/handlers"
	"attendance-system/middleware"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

func main() {
	// Initialize configuration
	config.Init()

	// Initialize database
	database.InitDB()
	defer database.CloseDB()

	// Create router
	r := mux.NewRouter()

	// Public routes
	r.HandleFunc("/api/login", handlers.Login).Methods("POST")
	r.HandleFunc("/api/register", handlers.Register).Methods("POST")

	// Protected routes
	api := r.PathPrefix("/api").Subrouter()
	api.Use(middleware.AuthMiddleware)

	// User routes
	api.HandleFunc("/users/me", handlers.GetCurrentUser).Methods("GET")
	api.HandleFunc("/users", handlers.GetAllUsers).Methods("GET")
	api.HandleFunc("/users/{id}", handlers.UpdateUser).Methods("PUT")

	// Class routes
	api.HandleFunc("/classes", handlers.GetClasses).Methods("GET")
	api.HandleFunc("/classes", handlers.CreateClass).Methods("POST")
	api.HandleFunc("/classes/{id}", handlers.GetClass).Methods("GET")
	api.HandleFunc("/classes/{id}", handlers.UpdateClass).Methods("PUT")
	api.HandleFunc("/classes/{id}", handlers.DeleteClass).Methods("DELETE")

	// Attendance routes
	api.HandleFunc("/attendance", handlers.GetAttendance).Methods("GET")
	api.HandleFunc("/attendance/mark", handlers.MarkAttendance).Methods("POST")
	api.HandleFunc("/attendance/qr/{classId}", handlers.GenerateQRCode).Methods("GET")
	api.HandleFunc("/attendance/scan", handlers.ScanQRCode).Methods("POST")
	api.HandleFunc("/attendance/report", handlers.GetAttendanceReport).Methods("GET")
	api.HandleFunc("/attendance/stats", handlers.GetAttendanceStats).Methods("GET")

	// CORS configuration
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	handler := c.Handler(r)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
