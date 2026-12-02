package tasks

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)


func Task1(people map[string]int) map[string]int {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Исходная карта:")
	printPeople(people)

	
	for {
		fmt.Println("\n Добавление нового человека ")
		fmt.Println("(введите 'exit' для завершения)")

		fmt.Print("Введите имя: ")
		name, _ := reader.ReadString('\n')
		name = strings.TrimSpace(name)

		if strings.ToLower(name) == "exit" {

			break
		}

		if name == "" {
			fmt.Println(" Имя не может быть пустым!")
			continue
		}

		
		fmt.Print("Введите возраст: ")
		ageStr, _ := reader.ReadString('\n')
		ageStr = strings.TrimSpace(ageStr)

		age, err := strconv.Atoi(ageStr)
		if err != nil {
			fmt.Printf(" '%s' - не число! Попробуйте снова.\n", ageStr)
			continue
		}

		people[name] = age
		fmt.Printf(" Добавлен: %s (%d лет)\n", name, age)
	}

	
	fmt.Println("\n Итоговая карта ")
	printPeople(people)
	fmt.Printf("\nВсего записей: %d\n", len(people))

	return people
}

func printPeople(people map[string]int) {
	if len(people) == 0 {
		fmt.Println("  (пусто)")
		return
	}
	for name, age := range people {
		fmt.Printf("  %-10s - %d лет\n", name, age)
	}
}
