package main

import "fmt"

const N = 10

func inputArray(a *[N]int) {
	for i := 0; i < N; i++ {
		a[i] = readInt(fmt.Sprintf("a%d = ", i+1))
	}
}

func outputArray(a [N]int) {
	fmt.Println("Масив:", a)
}

func calculate(a [N]int) (int, int) {
	min := a[0]
	max := a[1]

	for i := 2; i < N; i++ {
		if i%2 == 0 {
			if a[i] < min {
				min = a[i]
			}
		} else {
			if a[i] > max {
				max = a[i]
			}
		}
	}

	return max, min
}

func task1() {
	var a [N]int

	fmt.Println("Введіть 10 елементів масиву:")
	inputArray(&a)

	outputArray(a)

	max, min := calculate(a)

	fmt.Println("max(a2, a4, ...) =", max)
	fmt.Println("min(a1, a3, ...) =", min)
	fmt.Printf("max + min = %d + (%d) = %d\n", max, min, max+min)
}
