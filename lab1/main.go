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

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n========== МЕНЮ ==========")
		fmt.Println("1. Завдання 1 — Пошук найбільшого та найменшого чисел")
		fmt.Println("2. Завдання 2 — Кількість занять за днем тижня")
		fmt.Println("3. Завдання 3 — Обчислення значень функції")
		fmt.Println("4. Завдання 4 — Обробка масиву (фіксований масив)")
		fmt.Println("5. Завдання 4 — Обробка масиву (зріз)")
		fmt.Println("6. Завдання 5 — Обробка двовимірного масиву")
		fmt.Println("7. Завдання 6 — Пошук слів із м'яким знаком")
		fmt.Println("8. Завдання 7 — Обробка масиву структур")
		fmt.Println("0. Вихід із програми")
		fmt.Println("==================================")

		fmt.Print("Оберіть номер завдання: ")

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Помилка введення.")
			continue
		}

		choice, err := strconv.Atoi(strings.TrimSpace(input))
		if err != nil {
			fmt.Println("Помилка введення. Потрібно ввести ціле число.")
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
			fmt.Println("\n========== ЗАВДАННЯ 4 (МАСИВ) ==========")
			task4Array()
		case 5:
			fmt.Println("\n========== ЗАВДАННЯ 4 (ЗРІЗ) ==========")
			task4Slice()
		case 6:
			fmt.Println("\n========== ЗАВДАННЯ 5 ==========")
			task5()
		case 7:
			fmt.Println("\n========== ЗАВДАННЯ 6 ==========")
			task6()
		case 8:
			fmt.Println("\n========== ЗАВДАННЯ 7 ==========")
			task7()
		case 0:
			fmt.Println("\nЗавершення програми.")
			return
		default:
			fmt.Println("\nНекоректний вибір. Спробуйте ще раз.")
		}
	}
}
