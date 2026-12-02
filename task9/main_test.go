package main

import (
	"bufio"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestClientServer(t *testing.T) {
	// 6
	password := os.Getenv("USERS_PASSWORD")
	if password == "" {
		t.Skip("для проверки с запущенным сервером укажите пароль в USERS_PASSWORD")
	}
	for _, name := range []string{"первый", "второй"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			client := Client{address: httpAddress}
			var output bytes.Buffer
			menu := func(commands string) {
				output.Reset()
				input := strings.NewReader("админ\n" + password + "\n" + commands)
				console := Console{scanner: bufio.NewScanner(input), output: &output}
				console.menu(&client)
			}
			name := fmt.Sprintf("Проверка & %s %d", t.Name(), time.Now().UnixNano())
			menu("3\n" + name + "\n25\n0\n")
			var users []User
			err := client.request(http.MethodGet, "/users?name="+url.QueryEscape(name), nil, &users)
			if err != nil || len(users) != 1 {
				t.Fatalf("не удалось найти созданного пользователя: %v\n%s", err, &output)
			}
			user := users[0]
			id := strconv.FormatInt(user.ID, 10)
			path := "/users/" + id
			t.Cleanup(func() {
				if t.Failed() {
					client.request(http.MethodDelete, path, nil, nil)
				}
			})
			line := fmt.Sprintf("номер: %d, имя: %s, возраст: 25", user.ID, name)
			if !strings.Contains(output.String(), line) {
				t.Fatalf("неверный вывод после создания: %s", &output)
			}
			menu("1\n" + name + "\n25\n1\n0\n2\n" + id + "\n4\n" + id + "\n" + name + "\n26\n0\n")
			if strings.Count(output.String(), line) != 2 {
				t.Fatalf("неверный вывод списка или поиска по номеру: %s", &output)
			}
			if err := client.request(http.MethodGet, path, nil, &user); err != nil || user.Age != 26 {
				t.Fatalf("обновление не сохранилось: %v, %v", user, err)
			}
			menu("5\n" + id + "\n2\n" + id + "\n0\n")
			if !strings.Contains(output.String(), "пользователь удалён") || !strings.Contains(output.String(), "ошибка: пользователь не найден") {
				t.Fatalf("неверный вывод после удаления: %s", &output)
			}
		})
	}
}

func TestClientErrors(t *testing.T) {
	for _, test := range []struct {
		status int
		body   string
		want   string
	}{
		{401, `{"error":"требуется вход"}`, "требуется вход"},
		{500, "ошибка", "сервер вернул код 500"},
		{200, "{", "неверный формат ответа сервера"},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(test.status)
			fmt.Fprint(w, test.body)
		}))
		client := Client{address: server.URL}
		var users []User
		err := client.request(http.MethodGet, "/users", nil, &users)
		server.Close()
		if err == nil || err.Error() != test.want {
			t.Fatalf("ошибка %v, ожидалась %q", err, test.want)
		}
	}
}
