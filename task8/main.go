package main

import (
	"bufio"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	_ "modernc.org/sqlite"
)

const httpAddress = "localhost:8080"

func main() {
	// 1, 2, 3, 4
	db, err := openDatabase("users.db")
	if err != nil {
		fmt.Println("ошибка открытия базы:", err)
		return
	}
	defer db.Close()

	fmt.Print("Введите пароль для входа под именем админ: ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() || scanner.Text() == "" {
		fmt.Println("пароль не может быть пустым")
		return
	}

	server := Server{db: db, password: scanner.Text(), tokens: make(map[string]bool)}
	fmt.Println("HTTP-сервер:", httpAddress)
	fmt.Println(http.ListenAndServe(httpAddress, server.routes()))
}

type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Server struct {
	db       *sql.DB
	password string
	tokens   map[string]bool
	mu       sync.Mutex
}

func openDatabase(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, age INTEGER NOT NULL
	)`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/users", s.authorize(s.users))
	mux.HandleFunc("/users/", s.authorize(s.user))
	mux.HandleFunc("/login", s.login)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "маршрут не найден")
	})
	return mux
}

func (s *Server) users(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.listUsers(w, r)
	case http.MethodPost:
		s.saveUser(w, r, 0)
	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
	}
}

func (s *Server) user(w http.ResponseWriter, r *http.Request) {
	value := strings.TrimPrefix(r.URL.Path, "/users/")
	if value == "" || strings.Contains(value, "/") {
		writeError(w, http.StatusNotFound, "маршрут не найден")
		return
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "номер пользователя должен быть положительным целым числом")
		return
	}
	switch r.Method {
	case http.MethodGet:
		var user User
		err := s.db.QueryRow("SELECT id, name, age FROM users WHERE id = ?", id).Scan(&user.ID, &user.Name, &user.Age)
		if err != nil {
			databaseError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, user)
	case http.MethodPut:
		s.saveUser(w, r, id)
	case http.MethodDelete:
		err := s.db.QueryRow("DELETE FROM users WHERE id = ? RETURNING id", id).Scan(&id)
		if err != nil {
			databaseError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
	}
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	limit, err := queryNumber(params.Get("limit"), 10)
	if err != nil || limit < 1 {
		writeError(w, http.StatusBadRequest, "размер страницы должен быть положительным целым числом")
		return
	}
	offset, err := queryNumber(params.Get("offset"), 0)
	if err != nil || offset < 0 {
		writeError(w, http.StatusBadRequest, "смещение должно быть неотрицательным целым числом")
		return
	}
	query := "SELECT id, name, age FROM users WHERE instr(name, ?) > 0"
	args := []interface{}{params.Get("name")}
	if value := params.Get("age"); value != "" {
		age, err := strconv.Atoi(value)
		if err != nil || age < 0 {
			writeError(w, http.StatusBadRequest, "возраст должен быть неотрицательным целым числом")
			return
		}
		query += " AND age = ?"
		args = append(args, age)
	}
	query += " ORDER BY id LIMIT ? OFFSET ?"
	rows, err := s.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		databaseError(w, err)
		return
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Name, &user.Age); err != nil {
			databaseError(w, err)
			return
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		databaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func queryNumber(value string, fallback int) (int, error) {
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}

func (s *Server) saveUser(w http.ResponseWriter, r *http.Request, id int64) {
	var data struct {
		Name string `json:"name"`
		Age  *int   `json:"age"`
	}
	if err := readJSON(r, &data); err != nil {
		writeError(w, http.StatusBadRequest, "неверный формат данных")
		return
	}
	user := User{ID: id, Name: strings.TrimSpace(data.Name)}
	if user.Name == "" {
		writeError(w, http.StatusBadRequest, "введите имя пользователя")
		return
	}
	if data.Age == nil || *data.Age < 0 {
		writeError(w, http.StatusBadRequest, "возраст должен быть неотрицательным целым числом")
		return
	}
	user.Age = *data.Age
	status := http.StatusOK
	var row *sql.Row
	if id == 0 {
		row = s.db.QueryRow("INSERT INTO users (name, age) VALUES (?, ?) RETURNING id", user.Name, user.Age)
		status = http.StatusCreated
	} else {
		row = s.db.QueryRow("UPDATE users SET name = ?, age = ? WHERE id = ? RETURNING id", user.Name, user.Age, id)
	}
	if err := row.Scan(&user.ID); err != nil {
		databaseError(w, err)
		return
	}
	writeJSON(w, status, user)
}

func readJSON(r *http.Request, data interface{}) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, data)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func databaseError(w http.ResponseWriter, err error) {
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "пользователь не найден")
		return
	}
	fmt.Println("ошибка базы данных:", err)
	writeError(w, http.StatusInternalServerError, "ошибка базы данных")
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
		return
	}
	var data struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &data); err != nil {
		writeError(w, http.StatusBadRequest, "неверный формат данных")
		return
	}
	if data.Login != "админ" || data.Password != s.password {
		writeError(w, http.StatusUnauthorized, "неверное имя или пароль")
		return
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать токен")
		return
	}
	token := hex.EncodeToString(key)
	s.mu.Lock()
	s.tokens[token] = true
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (s *Server) authorize(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		s.mu.Lock()
		ok := s.tokens[strings.TrimPrefix(header, "Bearer ")]
		s.mu.Unlock()
		if !strings.HasPrefix(header, "Bearer ") || !ok {
			writeError(w, http.StatusUnauthorized, "требуется вход")
			return
		}
		next(w, r)
	}
}
