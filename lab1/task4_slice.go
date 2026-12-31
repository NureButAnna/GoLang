package main

import "fmt"

func task4Slice() {
	n := readInt("Введіть кількість елементів масиву: ")

	if n < 1 {
		fmt.Println("Некоректна кількість елементів")
		return
	}

	numbers := make([]int, n)

	fmt.Println("Введіть елементи масиву:")
	for i := 0; i < n; i++ {
		numbers[i] = readInt("")
	}

	fmt.Println("Початковий масив:", numbers)

	// 1. Видалення максимального елемента
	maxIndex := 0

	for i := 1; i < len(numbers); i++ {
		if numbers[i] > numbers[maxIndex] {
			maxIndex = i
		}
	}

	numbers = append(numbers[:maxIndex], numbers[maxIndex+1:]...)

	fmt.Println("Після видалення максимального:", numbers)

	// 2. Додавання K елементів на початок
	k := readInt("Скільки елементів додати (K): ")

	if k < 0 {
		fmt.Println("Некоректне значення K")
		return
	}

	newElements := make([]int, k)

	fmt.Println("Введіть нові елементи:")
	for i := 0; i < k; i++ {
		newElements[i] = readInt("")
	}

	numbers = append(newElements, numbers...)

	fmt.Println("Після додавання:", numbers)

	// 3. Перевертання масиву
	for i, j := 0, len(numbers)-1; i < j; i, j = i+1, j-1 {
		numbers[i], numbers[j] = numbers[j], numbers[i]
	}

	fmt.Println("Перевернутий масив:", numbers)

	// 4. Пошук першого парного елемента
	found := false

	for _, value := range numbers {
		if value%2 == 0 {
			fmt.Println("Перший парний елемент:", value)
			found = true
			break
		}
	}

	if !found {
		fmt.Println("Парних елементів немає")
	}
}
