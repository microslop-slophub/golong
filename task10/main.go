package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const tcpAddress = "localhost:9000"
const httpAddress = "localhost:8080"

func main() {
	console := Console{scanner: bufio.NewScanner(os.Stdin), output: os.Stdout}
	console.menu()
}

type Console struct {
	scanner *bufio.Scanner
	output  io.Writer
}

type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Session struct {
	token   string
	role    string
	csrf    string
	expires time.Time
}

type Server struct {
	passwords map[string]string
	sessions  map[string]Session
	users     []User
	mu        sync.Mutex
}

func (c *Console) menu() {
	for {
		fmt.Fprintln(c.output, "1. Вычислить хэш")
		fmt.Fprintln(c.output, "2. Проверить хэш")
		fmt.Fprintln(c.output, "3. Зашифровать строку")
		fmt.Fprintln(c.output, "4. Расшифровать строку")
		fmt.Fprintln(c.output, "5. Создать ключи подписи")
		fmt.Fprintln(c.output, "6. Подписать сообщение")
		fmt.Fprintln(c.output, "7. Проверить подпись")
		fmt.Fprintln(c.output, "8. Создать сертификаты TLS")
		fmt.Fprintln(c.output, "9. Запустить TCP-сервер с TLS")
		fmt.Fprintln(c.output, "10. Отправить сообщение по TLS")
		fmt.Fprintln(c.output, "11. Запустить защищённый REST API")
		fmt.Fprintln(c.output, "0. Выход")
		choice := c.input("Выберите действие: ")
		var err error
		switch choice {
		case "1", "2":
			// 1
			algorithm := c.input("Алгоритм (MD5, SHA-256, SHA-512; Enter — SHA-256): ")
			var hash string
			hash, err = hashData(algorithm, c.input("Введите строку: "))
			if err == nil {
				if choice == "1" {
					fmt.Fprintln(c.output, "хэш:", hash)
				} else if strings.EqualFold(hash, c.input("Введите хэш: ")) {
					fmt.Fprintln(c.output, "хэш совпадает")
				} else {
					fmt.Fprintln(c.output, "хэш не совпадает")
				}
			}
		case "3", "4":
			// 2
			key := c.input("Введите ключ AES (16, 24 или 32 байта): ")
			var result string
			if choice == "3" {
				result, err = encrypt(key, c.input("Введите строку: "))
			} else {
				result, err = decrypt(key, c.input("Введите шифротекст: "))
			}
			if err == nil {
				fmt.Fprintln(c.output, "результат:", result)
			}
		case "5":
			// 3
			err = createKeys("keys")
			if err == nil {
				fmt.Fprintln(c.output, "ключи сохранены в папке keys")
			}
		case "6":
			var signature string
			signature, err = signMessage(filepath.Join("keys", "private.key"), c.input("Введите сообщение: "))
			if err == nil {
				fmt.Fprintln(c.output, "подпись:", signature)
			}
		case "7":
			path := c.input("Введите путь к открытому ключу отправителя: ")
			message := c.input("Введите полученное сообщение: ")
			var ok bool
			ok, err = verifyMessage(path, message, c.input("Введите подпись: "))
			if err == nil && ok {
				fmt.Fprintln(c.output, "подпись верна")
			} else if err == nil {
				fmt.Fprintln(c.output, "подпись неверна")
			}
		case "8":
			// 4
			err = createCertificates("certs")
			if err == nil {
				fmt.Fprintln(c.output, "сертификаты сохранены в папке certs")
			}
		case "9":
			err = c.tcpServer()
		case "10":
			err = c.tcpClient()
		case "11":
			// 5, 6
			err = c.httpServer()
		case "0", "":
			return
		default:
			fmt.Fprintln(c.output, "нет такого пункта")
		}
		if err != nil {
			fmt.Fprintln(c.output, "ошибка:", err)
		}
		fmt.Fprintln(c.output)
	}
}

func (c *Console) input(prompt string) string {
	fmt.Fprint(c.output, prompt)
	if !c.scanner.Scan() {
		return ""
	}
	return c.scanner.Text()
}

func hashData(algorithm string, data string) (string, error) {
	switch strings.ToUpper(algorithm) {
	case "MD5":
		return fmt.Sprintf("%x", md5.Sum([]byte(data))), nil
	case "", "SHA-256":
		return fmt.Sprintf("%x", sha256.Sum256([]byte(data))), nil
	case "SHA-512":
		return fmt.Sprintf("%x", sha512.Sum512([]byte(data))), nil
	default:
		return "", errors.New("неизвестный алгоритм хэширования")
	}
}

func newGCM(key string) (cipher.AEAD, error) {
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return nil, errors.New("ключ AES должен содержать 16, 24 или 32 байта")
	}
	return cipher.NewGCM(block)
}

func encrypt(key string, data string) (string, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	result := gcm.Seal(nonce, nonce, []byte(data), nil)
	return base64.StdEncoding.EncodeToString(result), nil
}

func decrypt(key string, data string) (string, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return "", err
	}
	result, err := base64.StdEncoding.DecodeString(data)
	if err != nil || len(result) < gcm.NonceSize()+gcm.Overhead() {
		return "", errors.New("неверный формат шифротекста")
	}
	text, err := gcm.Open(nil, result[:gcm.NonceSize()], result[gcm.NonceSize():], nil)
	if err != nil {
		return "", errors.New("неверный ключ или повреждённый шифротекст")
	}
	return string(text), nil
}

func createKeys(dir string) error {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "private.key"), private.Seed(), 0600); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "public.key"), public, 0644)
}

func signMessage(path string, message string) (string, error) {
	seed, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(seed) != ed25519.SeedSize {
		return "", errors.New("неверный закрытый ключ")
	}
	signature := ed25519.Sign(ed25519.NewKeyFromSeed(seed), []byte(message))
	return base64.StdEncoding.EncodeToString(signature), nil
}

func verifyMessage(path string, message string, signature string) (bool, error) {
	public, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	if len(public) != ed25519.PublicKeySize {
		return false, errors.New("неверный открытый ключ")
	}
	data, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return false, errors.New("неверный формат подписи")
	}
	return ed25519.Verify(ed25519.PublicKey(public), []byte(message), data), nil
}

func createCertificates(dir string) error {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	now := time.Now()
	ca := x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "task10 CA"},
		NotBefore: now.Add(-time.Minute), NotAfter: now.AddDate(1, 0, 0),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	data, err := x509.CreateCertificate(rand.Reader, &ca, &ca, public, private)
	if err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	if err := writePEM(filepath.Join(dir, "ca.crt"), "CERTIFICATE", data, 0644); err != nil {
		return err
	}
	for i, name := range []string{"server", "client"} {
		cert := x509.Certificate{
			SerialNumber: big.NewInt(int64(i + 2)), Subject: pkix.Name{CommonName: name},
			NotBefore: ca.NotBefore, NotAfter: ca.NotAfter, KeyUsage: x509.KeyUsageDigitalSignature,
		}
		if name == "server" {
			cert.DNSNames = []string{"localhost"}
			cert.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
		} else {
			cert.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
		}
		pub, key, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		data, err := x509.CreateCertificate(rand.Reader, &cert, &ca, pub, private)
		if err != nil {
			return err
		}
		if err := writePEM(filepath.Join(dir, name+".crt"), "CERTIFICATE", data, 0644); err != nil {
			return err
		}
		data, err = x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			return err
		}
		if err := writePEM(filepath.Join(dir, name+".key"), "PRIVATE KEY", data, 0600); err != nil {
			return err
		}
	}
	return nil
}

func writePEM(path string, kind string, data []byte, mode os.FileMode) error {
	return os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: data}), mode)
}

func tlsConfig(dir string, name string) (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(filepath.Join(dir, name+".crt"), filepath.Join(dir, name+".key"))
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "ca.crt"))
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(data) {
		return nil, errors.New("неверный сертификат центра сертификации")
	}
	config := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13}
	if name == "server" {
		config.ClientCAs = pool
		config.ClientAuth = tls.RequireAndVerifyClientCert
	} else {
		config.RootCAs = pool
		config.ServerName = "localhost"
	}
	return config, nil
}

func (c *Console) tcpServer() error {
	config, err := tlsConfig("certs", "server")
	if err != nil {
		return err
	}
	listener, err := tls.Listen("tcp", tcpAddress, config)
	if err != nil {
		return err
	}
	defer listener.Close()
	fmt.Fprintln(c.output, "TCP-сервер с TLS:", tcpAddress)
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(time.Minute))
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		fmt.Println("сообщение:", scanner.Text())
		if _, err := fmt.Fprintln(conn, "сообщение получено"); err != nil {
			return
		}
	}
}

func (c *Console) tcpClient() error {
	config, err := tlsConfig("certs", "client")
	if err != nil {
		return err
	}
	message := c.input("Введите сообщение: ")
	response, err := sendMessage(tcpAddress, config, message)
	if err != nil {
		return err
	}
	fmt.Fprintln(c.output, "ответ сервера:", response)
	return nil
}

func sendMessage(address string, config *tls.Config, message string) (string, error) {
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", address, config)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := fmt.Fprintln(conn, message); err != nil {
		return "", err
	}
	response, err := bufio.NewReader(conn).ReadString('\n')
	return strings.TrimSuffix(response, "\n"), err
}

func (c *Console) httpServer() error {
	admin := c.input("Введите пароль для входа под именем admin: ")
	user := c.input("Введите пароль для входа под именем user: ")
	if admin == "" || user == "" || admin == user {
		return errors.New("задайте разные непустые пароли")
	}
	server := Server{passwords: map[string]string{"admin": admin, "user": user}, sessions: make(map[string]Session), users: []User{}}
	httpServer := http.Server{Addr: httpAddress, Handler: server.routes(), ReadHeaderTimeout: 5 * time.Second, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS13}}
	fmt.Fprintln(c.output, "HTTPS-сервер:", httpAddress)
	return httpServer.ListenAndServeTLS(filepath.Join("certs", "server.crt"), filepath.Join("certs", "server.key"))
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/users", s.authorize(s.usersRoute))
	mux.HandleFunc("/login", s.login)
	mux.HandleFunc("/logout", s.authorize(s.logout))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "маршрут не найден")
	})
	return mux
}

func (s *Server) usersRoute(w http.ResponseWriter, r *http.Request, session Session) {
	switch r.Method {
	case http.MethodGet:
		s.mu.Lock()
		users := append([]User{}, s.users...)
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, users)
	case http.MethodPost:
		if session.role != "admin" {
			writeError(w, http.StatusForbidden, "требуется роль admin")
			return
		}
		var data struct {
			Name string `json:"name"`
			Age  *int   `json:"age"`
		}
		if err := readJSON(w, r, &data); err != nil {
			writeError(w, http.StatusBadRequest, "неверный формат данных")
			return
		}
		user := User{Name: strings.TrimSpace(data.Name)}
		if user.Name == "" || data.Age == nil || *data.Age < 0 {
			writeError(w, http.StatusBadRequest, "введите имя и неотрицательный возраст")
			return
		}
		s.mu.Lock()
		user.ID = int64(len(s.users) + 1)
		user.Age = *data.Age
		s.users = append(s.users, user)
		s.mu.Unlock()
		writeJSON(w, http.StatusCreated, user)
	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, data interface{}) error {
	kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || kind != "application/json" {
		return errors.New("требуется application/json")
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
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
	if err := readJSON(w, r, &data); err != nil {
		writeError(w, http.StatusBadRequest, "неверный формат данных")
		return
	}
	password, ok := s.passwords[data.Login]
	if !ok || subtle.ConstantTimeCompare([]byte(password), []byte(data.Password)) != 1 {
		writeError(w, http.StatusUnauthorized, "неверное имя или пароль")
		return
	}
	key := make([]byte, 64)
	if _, err := rand.Read(key); err != nil {
		writeError(w, http.StatusInternalServerError, "не удалось создать сессию")
		return
	}
	now := time.Now()
	session := Session{token: hex.EncodeToString(key[:32]), role: data.Login, csrf: hex.EncodeToString(key[32:]), expires: now.Add(time.Hour)}
	s.mu.Lock()
	for token, old := range s.sessions {
		if !now.Before(old.expires) {
			delete(s.sessions, token)
		}
	}
	s.sessions[session.token] = session
	s.mu.Unlock()
	setSessionCookie(w, session.token, 3600)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]string{"token": session.token, "csrf": session.csrf, "role": session.role})
}

func setSessionCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: "__Host-session", Value: token, Path: "/", MaxAge: maxAge,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}

func (s *Server) authorize(next func(http.ResponseWriter, *http.Request, Session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var token string
		header := r.Header.Get("Authorization")
		if strings.HasPrefix(header, "Bearer ") {
			token = strings.TrimPrefix(header, "Bearer ")
		} else if header == "" {
			if cookie, err := r.Cookie("__Host-session"); err == nil {
				token = cookie.Value
			}
		}
		s.mu.Lock()
		session, ok := s.sessions[token]
		s.mu.Unlock()
		if !ok || !time.Now().Before(session.expires) {
			writeError(w, http.StatusUnauthorized, "требуется вход")
			return
		}
		if r.Method != http.MethodGet && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(session.csrf)) != 1 {
			writeError(w, http.StatusForbidden, "неверный CSRF-токен")
			return
		}
		next(w, r, session)
	}
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, session Session) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeError(w, http.StatusMethodNotAllowed, "метод не поддерживается")
		return
	}
	s.mu.Lock()
	delete(s.sessions, session.token)
	s.mu.Unlock()
	setSessionCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}
