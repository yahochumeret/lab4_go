package tasks

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Task5 считывает числа и выводит их сумму
func Task5() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Введите числа через пробел:")
	fmt.Print("> ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	// Разбиваем строку по пробелам
	parts := strings.Fields(input)

	sum := 0
	count := 0
	for _, part := range parts {
		num, err := strconv.Atoi(part)
		if err != nil {
			fmt.Printf("   Пропущено '%s' (не число)\n", part)
			continue
		}
		sum += num
		count++
	}

	fmt.Printf("\nВведено чисел: %d\n", count)
	fmt.Printf("Сумма: %d\n", sum)

}
