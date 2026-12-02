package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	// 1
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		factorial(5)
	}()
	go func() {
		defer wg.Done()
		randomNumbers(5)
	}()
	go func() {
		defer wg.Done()
		sumSeries(5)
	}()
	wg.Wait()
	fmt.Println()

	// 2
	numbers := make(chan int)
	wg.Add(2)
	go func() {
		defer wg.Done()
		a, b := 0, 1
		for i := 0; i < 10; i++ {
			numbers <- a
			a, b = b, a+b
		}
		close(numbers)
	}()
	go func() {
		defer wg.Done()
		for num := range numbers {
			fmt.Println("число Фибоначчи:", num)
		}
	}()
	wg.Wait()
	fmt.Println()

	// 3
	randoms := make(chan int)
	checks := make(chan int)
	messages := make(chan string)
	go func() {
		for i := 0; i < 5; i++ {
			num := rand.Intn(100)
			randoms <- num
			checks <- num
		}
		close(randoms)
		close(checks)
	}()
	go func() {
		for num := range checks {
			if num%2 == 0 {
				messages <- fmt.Sprintf("число %d четное", num)
			} else {
				messages <- fmt.Sprintf("число %d нечетное", num)
			}
		}
		close(messages)
	}()
	for randoms != nil || messages != nil {
		select {
		case num, ok := <-randoms:
			if !ok {
				randoms = nil
				continue
			}
			fmt.Println("получено число:", num)
		case message, ok := <-messages:
			if !ok {
				messages = nil
				continue
			}
			fmt.Println(message)
		}
	}
	fmt.Println()

	// 4
	fmt.Println("ожидаемый счетчик:", 500000)
	fmt.Println("счетчик без мьютекса:", incrementCounter(false))
	fmt.Println("счетчик с мьютексом:", incrementCounter(true))
	fmt.Println()

	// 5
	requests := make(chan Request)
	go func() {
		for request := range requests {
			go calculate(request)
		}
	}()
	wg.Add(4)
	for _, operation := range []string{"+", "-", "*", "/"} {
		go func(operation string) {
			defer wg.Done()
			result := make(chan float64)
			requests <- Request{a: 10, b: 5, operation: operation, result: result}
			fmt.Println("10", operation, "5 =", <-result)
		}(operation)
	}
	wg.Wait()
	close(requests)
	fmt.Println()

	// 6
	fmt.Print("Введите количество воркеров: ")
	var count int
	if _, err := fmt.Scan(&count); err != nil || count < 1 {
		fmt.Println("количество воркеров должно быть положительным")
		return
	}
	jobs := make(chan string)
	results := make(chan string)
	wg.Add(count)
	for i := 0; i < count; i++ {
		go func() {
			defer wg.Done()
			for word := range jobs {
				results <- reverse(word)
			}
		}()
	}
	go func() {
		for _, word := range []string{"Go", "Голонг", "программирование", "горутина"} {
			jobs <- word
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()
	for result := range results {
		fmt.Println("перевернутая строка:", result)
	}
}

func factorial(n int) {
	result := 1
	for i := 1; i <= n; i++ {
		result *= i
		fmt.Println("факториал", i, ":", result)
		time.Sleep(100 * time.Millisecond)
	}
}

func randomNumbers(n int) {
	for i := 0; i < n; i++ {
		fmt.Println("случайное число:", rand.Intn(100))
		time.Sleep(100 * time.Millisecond)
	}
}

func sumSeries(n int) {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
		fmt.Println("сумма от 1 до", i, ":", sum)
		time.Sleep(100 * time.Millisecond)
	}
}

func incrementCounter(useMutex bool) int {
	var wg sync.WaitGroup
	var mu sync.Mutex
	counter := 0
	wg.Add(5)
	for i := 0; i < 5; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < 100000; j++ {
				if useMutex {
					mu.Lock()
				}
				counter++
				if useMutex {
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	return counter
}

type Request struct {
	a, b      float64
	operation string
	result    chan float64
}

func calculate(request Request) {
	result := 0.0
	switch request.operation {
	case "+":
		result = request.a + request.b
	case "-":
		result = request.a - request.b
	case "*":
		result = request.a * request.b
	case "/":
		if request.b != 0 {
			result = request.a / request.b
		}
	}
	request.result <- result
}

func reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
