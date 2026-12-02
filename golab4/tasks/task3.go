package tasks

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func DeleteByName(people map[string]int, name string) bool {
	if _, exists := people[name]; exists {
		delete(people, name)
		return true
	}
	return false
}


func Task3(people map[string]int) map[string]int {
	reader := bufio.NewReader(os.Stdin)

	if len(people) == 0 {
		fmt.Println(" Карта пуста! Заполните её в Задании 1.")
		return people
	}

	fmt.Println("Карта из Задания 1:")
	printPeople(people)

	for {
		if len(people) == 0 {
			fmt.Println("\n Карта пуста!")
			break
		}

		fmt.Println("\n--- Удаление записи ---")
		fmt.Println("(введите 'exit' для завершения)")
		fmt.Print("Введите имя: ")

		name, _ := reader.ReadString('\n')
		name = strings.TrimSpace(name)

		if name == "" {
			fmt.Println(" Имя не может быть пустым!")
			continue
		}

		lower := strings.ToLower(name)
		if lower == "exit" {
			
			break
		}

		if DeleteByName(people, name) {
			fmt.Printf(" Запись '%s' удалена\n", name)
			printPeople(people)
		} else {
			fmt.Printf(" Запись '%s' не найдена\n", name)
			fmt.Println("Доступные имена:")
			for n := range people {
				fmt.Printf("  • %s\n", n)
			}
		}
	}

	fmt.Println("\n Итоговая карта ")
	printPeople(people)
	fmt.Printf("Всего записей: %d\n", len(people))

	return people
}
