package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	// 1
	var num int
	fmt.Print("Введите число: ")
	fmt.Scan(&num)
	if num%2 == 0 {
		fmt.Println("число четное")
	} else {
		fmt.Println("число нечетное")
	}
	fmt.Println()

	// 2
	fmt.Println("знак 5:", sign(5))
	fmt.Println("знак -7:", sign(-7))
	fmt.Println("знак 0:", sign(0))
	fmt.Println()

	// 3
	for i := 1; i <= 10; i++ {
		fmt.Println(i)
	}
	fmt.Println()

	// 4
	str := "Голонг"
	fmt.Println("строка:", str)
	fmt.Println("длина:", stringLength(str))
	fmt.Println()

	// 5
	rect := Rectangle{width: 4, height: 5}
	fmt.Println("площадь прямоугольника:", rect.Area())
	fmt.Println()

	// 6
	fmt.Println("среднее 7 и 10:", average(7, 10))
}

type Rectangle struct {
	width  float64
	height float64
}

func (r Rectangle) Area() float64 {
	return r.width * r.height
}

func sign(n int) string {
	if n > 0 {
		return "Положительное"
	} else if n < 0 {
		return "Отрицательное"
	}
	return "Ноль"
}

func stringLength(s string) int {
	return utf8.RuneCountInString(s)
}

func average(a, b int) float64 {
	return float64(a+b) / 2
}
