package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

const tcpAddress = "localhost:9000"
const httpAddress = "localhost:8080"

func main() {
	fmt.Print("Введите режим (server/client/http): ")
	var mode string
	fmt.Scanln(&mode)
	switch mode {
	case "server":
		// 1, 3
		tcpServer()
	case "client":
		// 2
		tcpClient()
	case "http":
		// 4, 5, 6
		httpServer()
	}
}

func tcpServer() {
	listener, err := net.Listen("tcp", tcpAddress)
	if err != nil {
		fmt.Println(err)
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		listener.Close()
	}()

	var wg sync.WaitGroup
	var mu sync.Mutex
	connections := make(map[net.Conn]bool)
	fmt.Println("TCP-сервер:", tcpAddress)
	for {
		conn, err := listener.Accept()
		if err != nil {
			break
		}
		mu.Lock()
		connections[conn] = true
		mu.Unlock()
		wg.Add(1)
		go func(conn net.Conn) {
			defer wg.Done()
			handleConnection(conn)
			mu.Lock()
			delete(connections, conn)
			mu.Unlock()
		}(conn)
	}
	listener.Close()
	mu.Lock()
	for conn := range connections {
		conn.SetDeadline(time.Now().Add(5 * time.Second))
	}
	mu.Unlock()
	wg.Wait()
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		fmt.Println("сообщение:", scanner.Text())
		if _, err := fmt.Fprintln(conn, "сообщение получено"); err != nil {
			return
		}
	}
}

func tcpClient() {
	conn, err := net.Dial("tcp", tcpAddress)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()
	fmt.Print("Введите сообщение: ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}
	if _, err := fmt.Fprintln(conn, scanner.Text()); err != nil {
		return
	}
	response := bufio.NewScanner(conn)
	if response.Scan() {
		fmt.Println("ответ сервера:", response.Text())
	}
}

func httpServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", hello)
	mux.HandleFunc("/data", data)
	chat := Chat{clients: make(map[*websocket.Conn]bool)}
	mux.HandleFunc("/ws", chat.handle)
	fmt.Println("HTTP-сервер:", httpAddress)
	fmt.Println(http.ListenAndServe(httpAddress, logging(mux)))
}

func hello(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintln(w, "Привет!")
}

func data(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var data map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	fmt.Println("данные:", data)
	fmt.Fprintln(w, "данные получены")
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		fmt.Println(r.Method, r.URL, time.Since(start))
	})
}

type Chat struct {
	clients map[*websocket.Conn]bool
	mu      sync.Mutex
}

func (c *Chat) handle(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c.mu.Lock()
	c.clients[conn] = true
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.clients, conn)
		c.mu.Unlock()
		conn.Close()
	}()
	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			return
		}
		c.mu.Lock()
		for client := range c.clients {
			client.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := client.WriteMessage(messageType, message); err != nil {
				client.Close()
				delete(c.clients, client)
			}
		}
		c.mu.Unlock()
	}
}
