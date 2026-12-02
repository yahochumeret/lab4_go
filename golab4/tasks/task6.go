package tasks

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Task6 считывает числа от пользователя и выводит их в обратном порядке
func Task6() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Введите числа через пробел:")
	fmt.Print("> ")

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	if input == "" {
		fmt.Println("Вы не ввели ни одного числа")
		return
	}

	// Разбиваем строку по пробелам
	parts := strings.Fields(input)

	// Преобразуем в срез чисел
	numbers := make([]int, 0, len(parts))
	for _, part := range parts {
		num, err := strconv.Atoi(part)
		if err != nil {
			fmt.Printf("   Пропущено '%s' (не число)\n", part)
			continue
		}
		numbers = append(numbers, num)
	}

	if len(numbers) == 0 {
		fmt.Println("Не введено ни одного корректного числа!")
		return
	}

	// Способ 1: вывод с конца
	fmt.Print("Вывод с конца: ")
	for i := len(numbers) - 1; i >= 0; i-- {
		fmt.Printf("%d ", numbers[i])
	}
	fmt.Println()

}
