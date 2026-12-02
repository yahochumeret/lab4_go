package tasks

import "fmt"

func AverageAge(people map[string]int) float64 {
	if len(people) == 0 {
		return 0
	}
	sum := 0
	for _, age := range people {
		sum += age
	}
	return float64(sum) / float64(len(people))
}

// Task2 принимает карту из main.go
func Task2(people map[string]int) {
	if len(people) == 0 {
		fmt.Println(" Карта пуста заполните её в задании 1")
		return
	}

	fmt.Println("Карта из Задания 1:")
	printPeople(people)

	avg := AverageAge(people)
	fmt.Printf("\nСредний возраст: %.2f лет\n", avg)
}
