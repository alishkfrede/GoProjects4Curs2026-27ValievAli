package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"time"

	_ "github.com/lib/pq"
	"gopkg.in/gomail.v2"
)

var db *sql.DB

// --- НАСТРОЙКИ SMTP (ЗАПОЛНИ СВОИМИ ДАННЫМИ!) ---
const (
	smtpHost     = "smtp.gmail.com"
	smtpPort     = 587
	smtpUser     = "d3zly.199@gmail.com" // <-- ВПИШИ СЮДА СВОЮ ПОЧТУ
	smtpPassword = "xxxx xxxx xxxx xxxx"  // <-- ВПИШИ СЮДА 16-ЗНАЧНЫЙ ПАРОЛЬ ПРИЛОЖЕНИЯ GOOGLE
	senderEmail  = "d3zly.199@gmail.com" // <-- ВПИШИ СЮДА СВОЮ ПОЧТУ
)

type EmailRequest struct {
	Email string `json:"email"`
}

type CodeRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

func initDB() {
	var err error
	connStr := "user=postgres password= sslmode=disable host=localhost port=5432 dbname=postgres"
	db, err = sql.Open("postgres", connStr)
	if err != nil { log.Fatal(err) }
	
	var exists bool
	db.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = 'haribo_store')").Scan(&exists)
	if !exists { db.Exec("CREATE DATABASE haribo_store") }
	db.Close()

	connStr = "user=postgres password= sslmode=disable host=localhost port=5432 dbname=haribo_store"
	db, err = sql.Open("postgres", connStr)
	if err != nil { log.Fatal(err) }
	db.Ping()
	
	db.Exec(`CREATE TABLE IF NOT EXISTS auth_codes (
		email VARCHAR(255) PRIMARY KEY,
		code VARCHAR(6),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	log.Println("✅ DB Ready")
}

func generateCode() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(900000))
	return fmt.Sprintf("%06d", n.Int64()+100000)
}

func sendEmail(to, code string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", senderEmail)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Код подтверждения Haribo Store 🍬")
	m.SetBody("text/html", fmt.Sprintf("<h2>Ваш код для входа: <b>%s</b></h2>", code))

	d := gomail.NewDialer(smtpHost, smtpPort, smtpUser, smtpPassword)
	return d.DialAndSend(m)
}

func requestCodeHandler(w http.ResponseWriter, r *http.Request) {
	var req EmailRequest
	json.NewDecoder(r.Body).Decode(&req)

	code := generateCode()
	_, err := db.Exec("INSERT INTO auth_codes (email, code) VALUES ($1, $2) ON CONFLICT (email) DO UPDATE SET code = $2, created_at = NOW()", req.Email, code)
	if err != nil {
		http.Error(w, "DB Error", http.StatusInternalServerError)
		return
	}

	err = sendEmail(req.Email, code)
	if err != nil {
		log.Printf("⚠️ SMTP Error: %v. DEBUG CODE FOR %s IS: %s", err, req.Email, code)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Email sending failed (check server logs for code)", 
			"debug_code": code,
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Code sent to email"})
}

func verifyCodeHandler(w http.ResponseWriter, r *http.Request) {
	var req CodeRequest
	json.NewDecoder(r.Body).Decode(&req)

	var storedCode string
	var createdAt time.Time
	err := db.QueryRow("SELECT code, created_at FROM auth_codes WHERE email = $1", req.Email).Scan(&storedCode, &createdAt)
	if err != nil {
		http.Error(w, "Code not found", http.StatusUnauthorized)
		return
	}

	if time.Since(createdAt) > 5*time.Minute {
		http.Error(w, "Code expired", http.StatusUnauthorized)
		return
	}

	if storedCode != req.Code {
		http.Error(w, "Invalid code", http.StatusUnauthorized)
		return
	}

	db.Exec("DELETE FROM auth_codes WHERE email = $1", req.Email)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Login successful!", "email": req.Email})
}

// --- НАДЕЖНЫЙ CORS MIDDLEWARE ---
func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

func main() {
	initDB()
	
	// ВАЖНО: Только эти два пути!
	http.HandleFunc("/request-code", enableCORS(requestCodeHandler))
	http.HandleFunc("/verify-code", enableCORS(verifyCodeHandler))
	
	log.Println("🚀 Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}