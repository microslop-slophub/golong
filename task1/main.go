package main

import (
	"fmt"
	"time"
)

func main() {
	// 1
	now := time.Now()
	fmt.Println("Время:", now.Format("Mon, 02 Jan 2006 15:04:05"))

	// 2
	const age = 20
	const pi = 3.141
	const str = "Голонг"
	const isActive = true

	fmt.Println("int:", age)
	fmt.Println("float64:", pi)
	fmt.Println("string:", str)
	fmt.Println("bool:", isActive)
	fmt.Println()

	// 3
	city := "Самара"
	year := 2026
	temperature := 16.5
	fmt.Println("город:", city)
	fmt.Println("год:", year)
	fmt.Println("температура:", temperature)
	fmt.Println()

	// 4
	x := 17
	y := 5
	fmt.Println("сумма:", x+y)
	fmt.Println("разница:", x-y)
	fmt.Println("умножение:", x*y)
	fmt.Println("деление:", x/y)
	fmt.Println("остаток от деления:", x%y)
	fmt.Println()

	// 5
	sum, diff := sumAndDiff(10.5, 4.2)
	fmt.Println("сумма (float):", sum)
	fmt.Println("разница (float):", diff)
	fmt.Println()

	// 6
	fmt.Println("среднее:", average(4.0, 8.0, 15.0))
}

func sumAndDiff(a, b float64) (float64, float64) {
	return a + b, a - b
}

func average(a, b, c float64) float64 {
	return (a + b + c) / 3
}
