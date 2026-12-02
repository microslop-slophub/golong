package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestUserRoutes(t *testing.T) {
	// 5
	const first = `{"id":1,"name":"Аня","age":25}`
	const second = `{"id":2,"name":"Таня","age":25}`
	const third = `{"id":3,"name":"Таня","age":30}`
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
		want   string
	}{
		{"список", "GET", "/users", "", 200, "[" + first + "," + second + "," + third + "]"},
		{"часть имени", "GET", "/users?name=" + url.QueryEscape("Та"), "", 200, "[" + second + "," + third + "]"},
		{"имя и возраст", "GET", "/users?name=" + url.QueryEscape("Та") + "&age=25", "", 200, "[" + second + "]"},
		{"вторая страница", "GET", "/users?age=25&limit=1&offset=1", "", 200, "[" + second + "]"},
		{"конец списка", "GET", "/users?offset=3", "", 200, "[]"},
		{"нет совпадений", "GET", "/users?age=0", "", 200, "[]"},
		{"неверный размер", "GET", "/users?limit=0", "", 400, ""},
		{"неверное смещение", "GET", "/users?offset=-1", "", 400, ""},
		{"неверный фильтр", "GET", "/users?age=x", "", 400, ""},
		{"по номеру", "GET", "/users/1", "", 200, first},
		{"номер с буквой", "GET", "/users/x", "", 400, ""},
		{"нулевой номер", "GET", "/users/0", "", 400, ""},
		{"нет пользователя", "GET", "/users/4", "", 404, ""},
		{"создание", "POST", "/users", `{"name":"  Юля  ","age":0}`, 201, `{"id":4,"name":"Юля","age":0}`},
		{"пробелы в имени", "POST", "/users", `{"name":"  ","age":10}`, 400, ""},
		{"пропущен возраст", "POST", "/users", `{"name":"Аня"}`, 400, ""},
		{"лишние данные", "POST", "/users", `{"name":"Аня","age":25}{}`, 400, ""},
		{"обновление", "PUT", "/users/1", `{"name":"Анна","age":26}`, 200, `{"id":1,"name":"Анна","age":26}`},
		{"отрицательный возраст", "PUT", "/users/1", `{"name":"Аня","age":-1}`, 400, ""},
		{"неверный тип", "PUT", "/users/1", `{"name":"Аня","age":"два"}`, 400, ""},
		{"нет записи для обновления", "PUT", "/users/4", `{"name":"Аня","age":25}`, 404, ""},
		{"удаление", "DELETE", "/users/1", "", 204, ""},
		{"нет записи для удаления", "DELETE", "/users/4", "", 404, ""},
		{"метод списка", "PUT", "/users", "", 405, ""},
		{"метод записи", "POST", "/users/1", "", 405, ""},
		{"лишний сегмент пути", "GET", "/users/1/2", "", 404, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := testServer(t)
			handler := server.routes()
			response := request(handler, test.method, test.path, test.body, "Bearer ключ")
			if response.Code != test.status {
				t.Fatalf("код %d, ожидался %d: %s", response.Code, test.status, response.Body)
			}
			if test.status >= 400 {
				var message map[string]string
				if err := json.Unmarshal(response.Body.Bytes(), &message); err != nil || message["error"] == "" {
					t.Fatalf("неверный ответ об ошибке: %s", response.Body)
				}
				return
			}
			if got := strings.TrimSpace(response.Body.String()); got != test.want {
				t.Fatalf("ответ %s, ожидался %s", got, test.want)
			}
			switch test.method {
			case "POST", "PUT":
				var user User
				if err := json.Unmarshal(response.Body.Bytes(), &user); err != nil {
					t.Fatal(err)
				}
				var stored User
				err := server.db.QueryRow("SELECT id, name, age FROM users WHERE id = ?", user.ID).Scan(&stored.ID, &stored.Name, &stored.Age)
				if err != nil || stored != user {
					t.Fatalf("запись в базе: %v, ошибка: %v", stored, err)
				}
			case "DELETE":
				if got := request(handler, "GET", test.path, "", "Bearer ключ"); got.Code != 404 {
					t.Fatal("запись осталась после удаления")
				}
			}
		})
	}
}

func TestLogin(t *testing.T) {
	handler := testServer(t).routes()
	for _, test := range []struct {
		method string
		body   string
		status int
	}{
		{"GET", "", 405},
		{"POST", "{", 400},
		{"POST", `{"login":"админ","password":"чужой"}`, 401},
		{"POST", `{"login":"гость","password":"пароль"}`, 401},
	} {
		response := request(handler, test.method, "/login", test.body, "")
		if response.Code != test.status {
			t.Fatalf("код входа %d, ожидался %d", response.Code, test.status)
		}
	}
	tokens := []string{}
	for i := 0; i < 2; i++ {
		response := request(handler, "POST", "/login", `{"login":"админ","password":"пароль"}`, "")
		var session map[string]string
		if err := json.Unmarshal(response.Body.Bytes(), &session); err != nil || response.Code != 200 || session["token"] == "" {
			t.Fatalf("не удалось войти: %s", response.Body)
		}
		tokens = append(tokens, session["token"])
	}
	if tokens[0] == tokens[1] {
		t.Fatal("у двух клиентов одинаковые токены")
	}
	for _, token := range tokens {
		if response := request(handler, "GET", "/users", "", "Bearer "+token); response.Code != 200 {
			t.Fatalf("токен отклонён: %s", response.Body)
		}
	}
	for _, header := range []string{"", "Bearer чужой", tokens[0]} {
		if response := request(handler, "DELETE", "/users/1", "", header); response.Code != 401 {
			t.Fatalf("удаление без авторизации вернуло код %d", response.Code)
		}
	}
}

func testServer(t *testing.T) *Server {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	_, err = db.Exec("INSERT INTO users (name, age) VALUES ('Аня', 25), ('Таня', 25), ('Таня', 30)")
	if err != nil {
		t.Fatal(err)
	}
	return &Server{db: db, password: "пароль", tokens: map[string]bool{"ключ": true}}
}

func request(handler http.Handler, method string, path string, body string, header string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if header != "" {
		req.Header.Set("Authorization", header)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	return response
}
