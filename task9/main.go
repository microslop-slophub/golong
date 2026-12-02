package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
)

const httpAddress = "http://localhost:8080"

func main() {
	// 1, 5
	client := Client{address: httpAddress}
	console := Console{scanner: bufio.NewScanner(os.Stdin), output: os.Stdout}
	console.menu(&client)
}

type User struct {
	ID   int64  `json:"id,omitempty"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Client struct {
	address string
	token   string
}

type Console struct {
	scanner *bufio.Scanner
	output  io.Writer
}

func (c *Console) menu(client *Client) {
	// 4
	login := c.input("Введите имя для входа: ")
	password := c.input("Введите пароль: ")
	if err := client.login(login, password); err != nil {
		fmt.Fprintln(c.output, "ошибка входа:", err)
		return
	}

	// 1, 3
	for {
		fmt.Fprintln(c.output, "1. Список пользователей")
		fmt.Fprintln(c.output, "2. Найти пользователя по номеру")
		fmt.Fprintln(c.output, "3. Добавить пользователя")
		fmt.Fprintln(c.output, "4. Обновить пользователя")
		fmt.Fprintln(c.output, "5. Удалить пользователя")
		fmt.Fprintln(c.output, "0. Выход")
		choice := c.input("Выберите действие: ")
		path := "/users"
		if choice == "2" || choice == "4" || choice == "5" {
			id, err := strconv.ParseInt(c.input("Введите номер пользователя: "), 10, 64)
			if err != nil || id < 1 {
				fmt.Fprintln(c.output, "номер пользователя должен быть положительным целым числом")
				continue
			}
			path += "/" + strconv.FormatInt(id, 10)
		}
		var err error
		switch choice {
		case "1":
			err = c.listUsers(client)
		case "2":
			var user User
			err = client.request(http.MethodGet, path, nil, &user)
			if err == nil {
				c.printUser(user)
			}
		case "3":
			err = c.saveUser(client, http.MethodPost, path)
		case "4":
			err = c.saveUser(client, http.MethodPut, path)
		case "5":
			err = client.request(http.MethodDelete, path, nil, nil)
			if err == nil {
				fmt.Fprintln(c.output, "пользователь удалён")
			}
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

func (c *Console) listUsers(client *Client) error {
	fmt.Fprintln(c.output, "Нажмите Enter, чтобы пропустить параметр.")
	params := url.Values{}
	params.Set("name", c.input("Часть имени: "))
	params.Set("age", c.input("Возраст: "))
	params.Set("limit", c.input("Размер страницы: "))
	params.Set("offset", c.input("Сколько записей пропустить: "))
	var users []User
	if err := client.request(http.MethodGet, "/users?"+params.Encode(), nil, &users); err != nil {
		return err
	}
	if len(users) == 0 {
		fmt.Fprintln(c.output, "пользователи не найдены")
	}
	for _, user := range users {
		c.printUser(user)
	}
	return nil
}

func (c *Console) saveUser(client *Client, method string, path string) error {
	name := c.input("Введите имя пользователя: ")
	age, err := strconv.Atoi(c.input("Введите возраст: "))
	if err != nil {
		return errors.New("возраст должен быть целым числом")
	}
	var user User
	if err := client.request(method, path, User{Name: name, Age: age}, &user); err != nil {
		return err
	}
	c.printUser(user)
	return nil
}

func (c *Console) printUser(user User) {
	fmt.Fprintf(c.output, "номер: %d, имя: %s, возраст: %d\n", user.ID, user.Name, user.Age)
}

func (c *Client) login(login string, password string) error {
	var session struct {
		Token string `json:"token"`
	}
	err := c.request(http.MethodPost, "/login", map[string]string{"login": login, "password": password}, &session)
	if err != nil {
		return err
	}
	c.token = session.Token
	return nil
}

func (c *Client) request(method string, path string, data interface{}, result interface{}) error {
	// 2
	var body bytes.Buffer
	if data != nil {
		if err := json.NewEncoder(&body).Encode(data); err != nil {
			return err
		}
	}
	req, err := http.NewRequest(method, c.address+path, &body)
	if err != nil {
		return err
	}
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("не удалось связаться с сервером: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		var message struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(response.Body).Decode(&message); err != nil || message.Error == "" {
			return fmt.Errorf("сервер вернул код %d", response.StatusCode)
		}
		return errors.New(message.Error)
	}
	if result != nil {
		if err := json.NewDecoder(response.Body).Decode(result); err != nil {
			return errors.New("неверный формат ответа сервера")
		}
	}
	return nil
}
