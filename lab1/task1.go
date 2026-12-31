package main

import (
	"fmt"
)

func task1() {
	a := readInt("Введіть перше число: \n")
	b := readInt("Введіть друге число: \n")
	c := readInt("Введіть третє число: \n")

	max := a
	min := a

	if b > max {
		max = b
	}

	if c > max {
		max = c
	}

	if b < min {
		min = b
	}

	if c < min {
		min = c
	}

	fmt.Println("Найбільше число:", max)
	fmt.Println("Найменше число:", min)
	fmt.Println("Сума найбільшого та найменшого чисел:", max+min)
}
