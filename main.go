package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"strconv"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Course struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	FormulaType string `json:"formula_type"`
	MaxStudents int    `json:"max_students"`
	Fee         int    `json:"fee"`
	DateTime    string `json:"date_time"`
}

type Student struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

type Enrollment struct {
	ID        int64 `json:"id"`
	CourseID  int64 `json:"course_id"`
	StudentID int64 `json:"student_id"`
}

type Attendance struct {
	ID          int64  `json:"id"`
	CourseID    int64  `json:"course_id"`
	StudentID   int64  `json:"student_id"`
	CheckinTime string `json:"checkin_time"`
}

type Review struct {
	ID        int64 `json:"id"`
	CourseID  int64 `json:"course_id"`
	StudentID int64 `json:"student_id"`
	Rating    int   `json:"rating"`
}

type CourseStats struct {
	CourseID     int64   `json:"course_id"`
	Participants int     `json:"participants"`
	AvgRating    float64 `json:"avg_rating"`
}

var validFormulaTypes = map[string]bool{
	"冷制皂": true,
	"热制皂": true,
	"透明皂": true,
	"牛奶皂": true,
	"精油皂": true,
}

var db *sql.DB

func initDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./soap_courses.db")
	if err != nil {
		return err
	}

	statements := []string{
		`CREATE TABLE IF NOT EXISTS courses (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			formula_type TEXT NOT NULL,
			max_students INTEGER NOT NULL,
			fee INTEGER NOT NULL,
			date_time TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS students (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			phone TEXT UNIQUE NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS enrollments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			course_id INTEGER NOT NULL,
			student_id INTEGER NOT NULL,
			FOREIGN KEY (course_id) REFERENCES courses(id),
			FOREIGN KEY (student_id) REFERENCES students(id),
			UNIQUE(course_id, student_id)
		)`,
		`CREATE TABLE IF NOT EXISTS attendances (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			course_id INTEGER NOT NULL,
			student_id INTEGER NOT NULL,
			checkin_time TEXT NOT NULL,
			FOREIGN KEY (course_id) REFERENCES courses(id),
			FOREIGN KEY (student_id) REFERENCES students(id),
			UNIQUE(course_id, student_id)
		)`,
		`CREATE TABLE IF NOT EXISTS reviews (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			course_id INTEGER NOT NULL,
			student_id INTEGER NOT NULL,
			rating INTEGER NOT NULL CHECK(rating >= 1 AND rating <= 5),
			FOREIGN KEY (course_id) REFERENCES courses(id),
			FOREIGN KEY (student_id) REFERENCES students(id),
			UNIQUE(course_id, student_id)
		)`,
	}

	for _, stmt := range statements {
		_, err = db.Exec(stmt)
		if err != nil {
			return err
		}
	}

	return nil
}

func enableCORS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
	}
}

func handleCourses(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}

	switch r.Method {
	case "GET":
		rows, err := db.Query("SELECT id, name, formula_type, max_students, fee, date_time FROM courses ORDER BY date_time")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		courses := []Course{}
		for rows.Next() {
			var c Course
			err := rows.Scan(&c.ID, &c.Name, &c.FormulaType, &c.MaxStudents, &c.Fee, &c.DateTime)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			courses = append(courses, c)
		}
		json.NewEncoder(w).Encode(courses)

	case "POST":
		var c Course
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if !validFormulaTypes[c.FormulaType] {
			http.Error(w, "Invalid formula type, must be one of: 冷制皂, 热制皂, 透明皂, 牛奶皂, 精油皂", http.StatusBadRequest)
			return
		}

		res, err := db.Exec("INSERT INTO courses (name, formula_type, max_students, fee, date_time) VALUES (?, ?, ?, ?, ?)",
			c.Name, c.FormulaType, c.MaxStudents, c.Fee, c.DateTime)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		c.ID, _ = res.LastInsertId()
		json.NewEncoder(w).Encode(c)

	case "DELETE":
		idStr := r.URL.Path[len("/api/courses/"):]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "Invalid course ID", http.StatusBadRequest)
			return
		}
		_, err = db.Exec("DELETE FROM courses WHERE id = ?", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func handleStudents(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}

	switch r.Method {
	case "GET":
		rows, err := db.Query("SELECT id, name, phone FROM students ORDER BY name")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		students := []Student{}
		for rows.Next() {
			var s Student
			err := rows.Scan(&s.ID, &s.Name, &s.Phone)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			students = append(students, s)
		}
		json.NewEncoder(w).Encode(students)

	case "POST":
		var s Student
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		res, err := db.Exec("INSERT OR IGNORE INTO students (name, phone) VALUES (?, ?)", s.Name, s.Phone)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		id, _ := res.LastInsertId()
		if id == 0 {
			db.QueryRow("SELECT id FROM students WHERE phone = ?", s.Phone).Scan(&id)
		}
		s.ID = id
		json.NewEncoder(w).Encode(s)
	}
}

func handleEnrollments(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}

	switch r.Method {
	case "GET":
		courseID := r.URL.Query().Get("course_id")
		query := `
			SELECT e.id, e.course_id, e.student_id, s.name, s.phone
			FROM enrollments e
			JOIN students s ON e.student_id = s.id
		`
		var rows *sql.Rows
		var err error
		if courseID != "" {
			query += " WHERE e.course_id = ?"
			rows, err = db.Query(query, courseID)
		} else {
			rows, err = db.Query(query)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type EnrollmentWithStudent struct {
			ID          int64  `json:"id"`
			CourseID    int64  `json:"course_id"`
			StudentID   int64  `json:"student_id"`
			StudentName string `json:"student_name"`
			StudentPhone string `json:"student_phone"`
		}

		enrollments := []EnrollmentWithStudent{}
		for rows.Next() {
			var e EnrollmentWithStudent
			err := rows.Scan(&e.ID, &e.CourseID, &e.StudentID, &e.StudentName, &e.StudentPhone)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			enrollments = append(enrollments, e)
		}
		json.NewEncoder(w).Encode(enrollments)

	case "POST":
		var e Enrollment
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		tx, err := db.Begin()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var maxStudents, enrolled int
		err = tx.QueryRow("SELECT max_students FROM courses WHERE id = ?", e.CourseID).Scan(&maxStudents)
		if err != nil {
			tx.Rollback()
			http.Error(w, "Course not found", http.StatusNotFound)
			return
		}

		err = tx.QueryRow("SELECT COUNT(*) FROM enrollments WHERE course_id = ?", e.CourseID).Scan(&enrolled)
		if err != nil {
			tx.Rollback()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if enrolled >= maxStudents {
			tx.Rollback()
			http.Error(w, "Course is full", http.StatusBadRequest)
			return
		}

		res, err := tx.Exec("INSERT INTO enrollments (course_id, student_id) VALUES (?, ?)", e.CourseID, e.StudentID)
		if err != nil {
			tx.Rollback()
			http.Error(w, "Already enrolled or error: "+err.Error(), http.StatusBadRequest)
			return
		}

		if err := tx.Commit(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		e.ID, _ = res.LastInsertId()
		json.NewEncoder(w).Encode(e)
	}
}

func handleAttendance(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}

	switch r.Method {
	case "GET":
		courseID := r.URL.Query().Get("course_id")
		query := `
			SELECT a.id, a.course_id, a.student_id, a.checkin_time, s.name, s.phone
			FROM attendances a
			JOIN students s ON a.student_id = s.id
		`
		var rows *sql.Rows
		var err error
		if courseID != "" {
			query += " WHERE a.course_id = ?"
			rows, err = db.Query(query, courseID)
		} else {
			rows, err = db.Query(query)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type AttendanceWithStudent struct {
			ID          int64  `json:"id"`
			CourseID    int64  `json:"course_id"`
			StudentID   int64  `json:"student_id"`
			CheckinTime string `json:"checkin_time"`
			StudentName string `json:"student_name"`
			StudentPhone string `json:"student_phone"`
		}

		attendances := []AttendanceWithStudent{}
		for rows.Next() {
			var a AttendanceWithStudent
			err := rows.Scan(&a.ID, &a.CourseID, &a.StudentID, &a.CheckinTime, &a.StudentName, &a.StudentPhone)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			attendances = append(attendances, a)
		}
		json.NewEncoder(w).Encode(attendances)

	case "POST":
		var a Attendance
		if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		a.CheckinTime = time.Now().Format(time.RFC3339)

		res, err := db.Exec("INSERT INTO attendances (course_id, student_id, checkin_time) VALUES (?, ?, ?)",
			a.CourseID, a.StudentID, a.CheckinTime)
		if err != nil {
			http.Error(w, "Already checked in or error: "+err.Error(), http.StatusBadRequest)
			return
		}
		a.ID, _ = res.LastInsertId()
		json.NewEncoder(w).Encode(a)
	}
}

func handleReviews(w http.ResponseWriter, req *http.Request) {
	enableCORS(w, req)
	if req.Method == "OPTIONS" {
		return
	}

	switch req.Method {
	case "GET":
		courseID := req.URL.Query().Get("course_id")
		query := `
			SELECT r.id, r.course_id, r.student_id, r.rating, s.name, s.phone
			FROM reviews r
			JOIN students s ON r.student_id = s.id
		`
		var rows *sql.Rows
		var err error
		if courseID != "" {
			query += " WHERE r.course_id = ?"
			rows, err = db.Query(query, courseID)
		} else {
			rows, err = db.Query(query)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type ReviewWithStudent struct {
			ID          int64  `json:"id"`
			CourseID    int64  `json:"course_id"`
			StudentID   int64  `json:"student_id"`
			Rating      int    `json:"rating"`
			StudentName string `json:"student_name"`
			StudentPhone string `json:"student_phone"`
		}

		reviews := []ReviewWithStudent{}
		for rows.Next() {
			var r ReviewWithStudent
			err := rows.Scan(&r.ID, &r.CourseID, &r.StudentID, &r.Rating, &r.StudentName, &r.StudentPhone)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			reviews = append(reviews, r)
		}
		json.NewEncoder(w).Encode(reviews)

	case "POST":
		var r Review
		if err := json.NewDecoder(req.Body).Decode(&r); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if r.Rating < 1 || r.Rating > 5 {
			http.Error(w, "Rating must be between 1 and 5", http.StatusBadRequest)
			return
		}

		res, err := db.Exec("INSERT INTO reviews (course_id, student_id, rating) VALUES (?, ?, ?)",
			r.CourseID, r.StudentID, r.Rating)
		if err != nil {
			http.Error(w, "Already reviewed or error: "+err.Error(), http.StatusBadRequest)
			return
		}
		r.ID, _ = res.LastInsertId()
		json.NewEncoder(w).Encode(r)
	}
}

func handleCourseStats(w http.ResponseWriter, r *http.Request) {
	enableCORS(w, r)
	if r.Method == "OPTIONS" {
		return
	}

	rows, err := db.Query(`
		SELECT 
			c.id,
			COALESCE(e.count, 0) as participants,
			COALESCE(r.avg_rating, 0) as avg_rating
		FROM courses c
		LEFT JOIN (
			SELECT course_id, COUNT(*) as count 
			FROM enrollments 
			GROUP BY course_id
		) e ON c.id = e.course_id
		LEFT JOIN (
			SELECT course_id, AVG(rating) as avg_rating 
			FROM reviews 
			GROUP BY course_id
		) r ON c.id = r.course_id
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	stats := []struct {
		CourseID     int64   `json:"course_id"`
		Participants int     `json:"participants"`
		AvgRating    float64 `json:"avg_rating"`
	}{}

	for rows.Next() {
		var s struct {
			CourseID     int64   `json:"course_id"`
			Participants int     `json:"participants"`
			AvgRating    float64 `json:"avg_rating"`
		}
		err := rows.Scan(&s.CourseID, &s.Participants, &s.AvgRating)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		stats = append(stats, s)
	}
	json.NewEncoder(w).Encode(stats)
}

func main() {
	port := flag.Int("port", 4700, "Server port")
	flag.Parse()

	if err := initDB(); err != nil {
		fmt.Println("Database init error:", err)
		return
	}
	defer db.Close()

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	http.HandleFunc("/api/courses", handleCourses)
	http.HandleFunc("/api/courses/", handleCourses)
	http.HandleFunc("/api/students", handleStudents)
	http.HandleFunc("/api/enrollments", handleEnrollments)
	http.HandleFunc("/api/attendance", handleAttendance)
	http.HandleFunc("/api/reviews", handleReviews)
	http.HandleFunc("/api/course-stats", handleCourseStats)

	fmt.Printf("Server starting on port %d...\n", *port)
	http.ListenAndServe(fmt.Sprintf(":%d", *port), nil)
}
