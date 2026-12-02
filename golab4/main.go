package main

import (
	"fmt"
	"lab4-maps-strings/tasks"
)

func main() {
	fmt.Println(" Лабораторная работа №4 ")

	
	people := map[string]int{
		"Никита": 25,
		"Артём":   30,
		"Дима":    22,
	}

	
	fmt.Println("\n Задание 1: Карта имён и возрастов ")
	people = tasks.Task1(people)

	
	fmt.Println("\n Задание 2: Средний возраст ")
	tasks.Task2(people)

	
	fmt.Println("\n Задание 3: Удаление по имени ")
	people = tasks.Task3(people)

	
	fmt.Println("\n Задание 4: Верхний регистр ")
	tasks.Task4()

	
	fmt.Println("\n Задание 5: Сумма чисел ")
	tasks.Task5()

	fmt.Println("\n Задание 6: Обратный порядок ")
	tasks.Task6()
}
