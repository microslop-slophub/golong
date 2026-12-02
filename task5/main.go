package main

import (
	"fmt"
)

const pi = 3.141

func main() {
	// 1
	person := Person{name: "Аня", age: 25}
	person.PrintInfo()
	fmt.Println()

	// 2
	person.birthday()
	fmt.Println("после дня рождения:")
	person.PrintInfo()
	fmt.Println()

	// 3
	circle := Circle{radius: 5}
	fmt.Println("площадь круга:", circle.Area())
	fmt.Println()

	// 4
	shapes := []Shape{
		Rectangle{width: 4, height: 5},
		Circle{radius: 3},
	}
	fmt.Println("площадь прямоугольника:", shapes[0].Area())
	fmt.Println("площадь круга:", shapes[1].Area())
	fmt.Println()

	// 5
	printAreas(shapes)
	fmt.Println()

	// 6
	book := Book{title: "Норма", author: "Владимир Сорокин", year: 1979}
	var s Stringer = book
	fmt.Println("книга:", s.String())
}

type Person struct {
	name string
	age  int
}

func (p Person) PrintInfo() {
	fmt.Println("имя:", p.name)
	fmt.Println("возраст:", p.age)
}

func (p *Person) birthday() {
	p.age++
}

type Circle struct {
	radius float64
}

func (c Circle) Area() float64 {
	return pi * c.radius * c.radius
}

type Rectangle struct {
	width  float64
	height float64
}

func (r Rectangle) Area() float64 {
	return r.width * r.height
}

type Shape interface {
	Area() float64
}

func printAreas(shapes []Shape) {
	for _, shape := range shapes {
		fmt.Println("площадь:", shape.Area())
	}
}

type Stringer interface {
	String() string
}

type Book struct {
	title  string
	author string
	year   int
}

func (b Book) String() string {
	return fmt.Sprintf("%s, %s, %d", b.title, b.author, b.year)
}
