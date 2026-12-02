package tasks

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Task4 считывает строку и выводит её в верхнем регистре
func Task4() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Введите строку: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	upper := strings.ToUpper(input)

	fmt.Printf("Оригинал: %s\n", input)
	fmt.Printf("Верхний регистр: %s\n", upper)
}
