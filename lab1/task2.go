package main

import "fmt"

func task2() {
	lessons := map[int]string{
		1: "Сьогодні 2 заняття",
		2: "Сьогодні 0 занять",
		3: "Сьогодні 0 занять",
		4: "Сьогодні 4 заняття",
		5: "Сьогодні 1 заняття",
		6: "Сьогодні 4 заняття",
		7: "Сьогодні 0 занять",
	}

	var day int

	fmt.Println("Введіть день тижня (1-7):")
	fmt.Scan(&day)

	if day >= 1 && day <= 7 {
		fmt.Println(lessons[day])
	} else {
		fmt.Println("Некоректний номер дня тижня")
	}
}
