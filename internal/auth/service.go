package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/smtp" // Стандартная библиотека
	"obsidian-clone/internal/config"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	DB     *sql.DB
	Config *config.Config
}

func NewAuthService(db *sql.DB, cfg *config.Config) *AuthService {
	return &AuthService{DB: db, Config: cfg}
}

func (s *AuthService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func (s *AuthService) CheckPassword(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func (s *AuthService) RegisterUser(email, password string) error {
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return fmt.Errorf("invalid email format")
	}

	hash, err := s.HashPassword(password)
	if err != nil {
		return err
	}

	token := generateToken()

	// В реальном проекте токен нужно сохранить в БД (таблица verification_tokens)
	// Для примера просто выводим его в консоль и отправляем письмо
	fmt.Printf("Verification token for %s: %s\n", email, token)

	_, err = s.DB.Exec("INSERT INTO users (email, password_hash) VALUES ($1, $2)", email, hash)
	if err != nil {
		return err
	}

	go s.sendVerificationEmail(email, token)

	return nil
}

func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *AuthService) sendVerificationEmail(email, token string) {
	// Настройки SMTP (для Mailhog из docker-compose)
	host := s.Config.SMTPHost
	port := s.Config.SMTPPort
	addr := fmt.Sprintf("%s:%s", host, port)

	// Заголовки письма
	from := "noreply@obsidian.local"
	to := []string{email}
	subject := "Subject: Verify your Obsidian Clone Account\r\n"
	mime := "MIME-version: 1.0;\r\nContent-Type: text/plain; charset=\"UTF-8\";\r\n\r\n"
	body := fmt.Sprintf("Click here to verify: http://localhost:3000/verify?token=%s", token)
	
	msg := []byte(subject + mime + body)

	// Авторизация (для Mailhog она обычно не требуется, но для реальных серверов нужна)
	auth := smtp.PlainAuth("", from, "", host) // Пустой пароль для Mailhog

	err := smtp.SendMail(addr, auth, from, to, msg)
	if err != nil {
		fmt.Printf("Error sending email: %v\n", err)
	} else {
		fmt.Println("Verification email sent successfully to", email)
	}
}