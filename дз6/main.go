package main

import "fmt"

func main() {
	// Задание 1

	// temperature := 22

	// if temperature < 0 {
	// 	fmt.Println("Холодно")
	// } else if temperature >= 0 && temperature <= 20 {
	// 	fmt.Println("Тепло")
	// } else {
	// 	fmt.Println("Жарко")
	// }

	// Задание 2

	// var score int
	// fmt.Print("Введите свой счет: ")
	// fmt.Scan(&score)

	// if score >= 90 {
	// 	fmt.Println("Отлично")
	// } else if score <= 89 && score >= 70 {
	// 	fmt.Println("Хорошо")
	// } else if score <= 69 && score >= 50 {
	// 	fmt.Println("Удовлетворительно")
	// } else {
	// 	fmt.Println("Не сдал")
	// }

	// Задание 3

	// hour := 5

	// switch hour {
	// case 0, 1, 2, 3, 4, 5:
	// 	fmt.Println("Ночь")
	// case 6, 7, 8, 9, 10, 11:
	// 	fmt.Println("Утро")
	// case 12, 13, 14, 15, 16, 17:
	// 	fmt.Println("День")
	// case 18, 19, 20, 21, 22, 23:
	// 	fmt.Println("Вечер")
	// default:
	// 	fmt.Println("Неправильное время")
	// }

	// Задание 4

	// var number int
	// fmt.Print("Напишите любое число: ")
	// fmt.Scan(&number)

	// if number%2 == 0 {
	// 	fmt.Println("Чётное число")
	// } else {
	// 	fmt.Println("Нечётное число")
	// }

	// Задание 5

	// var day string
	// fmt.Print("Введите день недели на английском языке: ")
	// fmt.Scan(&day)

	// switch day {
	// case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
	// 	fmt.Println("Будний день")
	// case "Saturday", "Sunday":
	// 	fmt.Println("Выходной")
	// default:
	// 	fmt.Println("Некорректный день")
	// }

	// Задание 6

	// balance := 10

	// if balance >= 0 {
	// 	fmt.Println("Баланс положительный")
	// } else {
	// 	fmt.Println("Баланс отрицательный")
	// }

	// Задание 7

	// var age int
	// fmt.Print("Введите свой возраст: ")
	// fmt.Scan(&age)

	// if age < 13 {
	// 	fmt.Println("Ребёнок")
	// } else if age >= 13 && age <= 17 {
	// 	fmt.Println("Подросток")
	// } else {
	// 	fmt.Println("Взрослый")
	// }

	// Задание 8

	// var command string
	// fmt.Print("Введите команду: ")
	// fmt.Scan(&command)

	// switch command {
	// case "start":
	// 	fmt.Println("start")
	// case "stop":
	// 	fmt.Println("stop")
	// case "restart":
	// 	fmt.Println("restart")
	// default:
	// 	fmt.Println("Неизвестная команда")
	// }

	// Задание 9

	grade := 1

	switch grade {
	case 1:
		fmt.Println("A")
	case 2:
		fmt.Println("B")
	case 3:
		fmt.Println("C")
	case 4:
		fmt.Println("D")
	case 5:
		fmt.Println("F")
	default:
		fmt.Println("Некорректная оценка")
	}
}
