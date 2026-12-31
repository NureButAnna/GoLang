package main

import "fmt"

func task4Array() {
	const capacity = 100
	var numbers [capacity]int

	n := readInt("Введіть кількість елементів масиву: ")

	if n < 1 || n > capacity {
		fmt.Println("Некоректна кількість елементів")
		return
	}

	fmt.Println("Введіть елементи масиву:")
	for i := 0; i < n; i++ {
		numbers[i] = readInt("")
	}

	fmt.Println("Початковий масив:", numbers[:n])

	// 1. Видалення максимального елемента
	maxIndex := 0

	for i := 1; i < n; i++ {
		if numbers[i] > numbers[maxIndex] {
			maxIndex = i
		}
	}

	for i := maxIndex; i < n-1; i++ {
		numbers[i] = numbers[i+1]
	}

	n--
	fmt.Println("Після видалення максимального:", numbers[:n])

	// 2. Додавання K елементів на початок
	k := readInt("Скільки елементів додати (K): ")

	if k < 0 || k > capacity-n {
		fmt.Println("Неможливо додати таку кількість елементів")
		return
	}

	// Зсув елементів праворуч, щоб звільнити місце на початку
	for i := n + k - 1; i >= k; i-- {
		numbers[i] = numbers[i-k]
	}

	fmt.Println("Введіть нові елементи:")
	for i := 0; i < k; i++ {
		numbers[i] = readInt("")
	}

	n += k
	fmt.Println("Після додавання:", numbers[:n])

	// 3. Перевертання масиву
	for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
		numbers[i], numbers[j] = numbers[j], numbers[i]
	}

	fmt.Println("Перевернутий масив:", numbers[:n])

	// 4. Пошук першого парного елемента
	found := false

	for i := 0; i < n; i++ {
		if numbers[i]%2 == 0 {
			fmt.Println("Перший парний елемент:", numbers[i])
			found = true
			break
		}
	}

	if !found {
		fmt.Println("Парних елементів немає")
	}
}
