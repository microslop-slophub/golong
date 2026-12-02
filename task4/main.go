package main

import (
	"fmt"
	"strings"
)

func main() {
	// 1
	ages := map[string]int{
		"Аня":    25,
		"Борис":  30,
		"Виктор": 28,
	}
	ages["Гриша"] = 35
	fmt.Println("записи:")
	for name, age := range ages {
		fmt.Println(name, ":", age)
	}
	fmt.Println()

	// 2
	fmt.Println("средний возраст:", averageAge(ages))
	fmt.Println()

	// 3
	delete(ages, "Борис")
	fmt.Println("после удаления Борис:")
	for name, age := range ages {
		fmt.Println(name, ":", age)
	}
	fmt.Println()

	// 4
	fmt.Print("Введите строку: ")
	var str string
	fmt.Scan(&str)
	fmt.Println("в верхнем регистре:", strings.ToUpper(str))
	fmt.Println()

	// 5
	fmt.Print("Введите количество чисел: ")
	var n int
	fmt.Scan(&n)
	sum := 0
	for i := 0; i < n; i++ {
		fmt.Print("Введите число: ")
		var num int
		fmt.Scan(&num)
		sum += num
	}
	fmt.Println("сумма:", sum)
	fmt.Println()

	// 6
	fmt.Print("Введите количество чисел: ")
	var count int
	fmt.Scan(&count)
	numbers := make([]int, count)
	for i := 0; i < count; i++ {
		fmt.Print("Введите число: ")
		fmt.Scan(&numbers[i])
	}
	fmt.Println("в обратном порядке:")
	for i := len(numbers) - 1; i >= 0; i-- {
		fmt.Print(numbers[i], " ")
	}
	fmt.Println()
}

func averageAge(ages map[string]int) float64 {
	sum := 0
	for _, age := range ages {
		sum += age
	}
	return float64(sum) / float64(len(ages))
}
