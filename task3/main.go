package main

import (
	"fmt"
	"unicode/utf8"

	"golong/task3/mathutils"
	"golong/task3/stringutils"
)

func main() {
	// 1, 2
	fmt.Print("Введите число: ")
	var num int
	fmt.Scan(&num)
	fmt.Println("факториал", num, ":", mathutils.Factorial(num))
	fmt.Println()

	// 3
	str := "Голонг"
	fmt.Println("строка:", str)
	fmt.Println("перевернутая строка:", stringutils.Reverse(str))
	fmt.Println()

	// 4
	var numbers [5]int
	for i := 0; i < len(numbers); i++ {
		numbers[i] = (i + 1) * 3
	}
	fmt.Println("массив:")
	for i, value := range numbers {
		fmt.Println("элемент", i, ":", value)
	}
	fmt.Println()

	// 5
	slice := numbers[1:4]
	fmt.Println("срез из массива:", slice)
	slice = append(slice, 100, 200)
	fmt.Println("после добавления элементов:", slice)
	slice = append(slice[:2], slice[3:]...)
	fmt.Println("после удаления элемента:", slice)
	fmt.Println()

	// 6
	words := []string{"Go", "Голонг", "программирование", "массив"}
	fmt.Println("строки:", words)
	fmt.Println("самая длинная строка:", longestString(words))
}

func longestString(words []string) string {
	longest := words[0]
	for _, word := range words {
		if utf8.RuneCountInString(word) > utf8.RuneCountInString(longest) {
			longest = word
		}
	}
	return longest
}
