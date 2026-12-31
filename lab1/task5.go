package main

import "fmt"

func task5() {
	var numbers [4][5]int

	for i := 0; i < 4; i++ {
		for j := 0; j < 5; j++ {
			numbers[i][j] = readInt(fmt.Sprintf("Введіть елемент [%d][%d]: ", i, j))
		}
	}

	for i := 0; i < 4; i++ {
		product := 1
		sum := 0

		// Обчислення добутку елементів рядка
		for j := 0; j < 5; j++ {
			product *= numbers[i][j]
		}

		// Перевірка, чи добуток непарний
		if product%2 != 0 {
			for j := 0; j < 5; j++ {
				if numbers[i][j] > 0 {
					sum += numbers[i][j]
				}
			}

			fmt.Printf("Рядок %d: сума позитивних чисел = %d\n", i+1, sum)
		} else {
			fmt.Printf("Рядок %d: добуток парний\n", i+1)
		}
	}
}
