package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func readInt(prompt string) int {
	for {
		fmt.Print(prompt)
		var text string
		if _, err := fmt.Scan(&text); err != nil {
			return 0
		}
		number, err := strconv.Atoi(text)
		if err == nil {
			return number
		}
		fmt.Println("Помилка: введіть ціле число.")
	}
}

func readFloat(prompt string) float64 {
	for {
		fmt.Print(prompt)
		var text string
		if _, err := fmt.Scan(&text); err != nil {
			return 0
		}
		number, err := strconv.ParseFloat(text, 64)
		if err == nil {
			return number
		}
		fmt.Println("Помилка: введіть число, дробову частину пишіть через крапку.")
	}
}

func readLine(prompt string) string {
	fmt.Print(prompt)
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())
		if text != "" {
			return text
		}
	}
	return ""
}

func main() {
	var choice int

	for {
		fmt.Println("\n=========== МЕНЮ ===========")
		fmt.Println("1. Завдання 1 - Обробка масиву")
		fmt.Println("2. Завдання 2 - Обчислення виразу")
		fmt.Println("3. Завдання 3 - Матриця за схемою")
		fmt.Println("4. Завдання 4 - Видалення голосних")
		fmt.Println("5. Завдання 5 - Пошук фрагмента в рядках")
		fmt.Println("0. Вихід")
		fmt.Println("==================================")

		fmt.Print("Оберіть пункт: ")

		if _, err := fmt.Scan(&choice); err != nil {
			fmt.Println("Неправильне введення. Будь ласка, введіть число.")
			var discard string
			fmt.Scan(&discard)
			continue
		}

		switch choice {
		case 1:
			fmt.Println("\n========== ЗАВДАННЯ 1 ==========")
			task1()
		case 2:
			fmt.Println("\n========== ЗАВДАННЯ 2 ==========")
			task2()
		case 3:
			fmt.Println("\n========== ЗАВДАННЯ 3 ==========")
			task3()
		case 4:
			fmt.Println("\n========== ЗАВДАННЯ 4 ==========")
			task4()
		case 5:
			fmt.Println("\n========== ЗАВДАННЯ 5 ==========")
			task5()
		case 0:
			fmt.Println("Завершення програми.")
			return
		default:
			fmt.Println("Помилка: введіть число від 0 до 5.")
		}
	}
}
