package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type person struct {
	name    string
	address string
	age     int
}

func readLine(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	text := ""
	for text == "" && scanner.Scan() {
		text = strings.TrimSpace(scanner.Text())
	}
	return text
}

func inputPerson(scanner *bufio.Scanner) person {
	var p person
	p.name = readLine(scanner, "Введіть ім'я: ")
	p.address = readLine(scanner, "Введіть адресу: ")

	for {
		text := readLine(scanner, "Введіть вік: ")
		age, err := strconv.Atoi(text)
		if text == "" || (err == nil && age >= 0) {
			p.age = age
			return p
		}
		fmt.Println("Помилка: вік має бути цілим невід'ємним числом.")
	}
}

func task7() {
	var people [6]person
	scanner := bufio.NewScanner(os.Stdin)

	for i := 0; i < 5; i++ {
		fmt.Printf("\n--- Особа #%d ---\n", i+1)
		people[i] = inputPerson(scanner)
	}

	fmt.Println("\n=== Імена на літеру 'A' ===")
	for _, p := range people {
		if strings.HasPrefix(p.name, "A") || strings.HasPrefix(p.name, "А") {
			fmt.Println(p.name, "|", p.address, "|", p.age)
		}
	}

	number, _ := strconv.Atoi(readLine(scanner, "\nВведіть номер нового рядка (1-6): "))
	if number < 1 || number > 6 {
		fmt.Println("Неправильний номер.")
		return
	}

	for i := 5; i >= number; i-- {
		people[i] = people[i-1]
	}
	people[number-1] = inputPerson(scanner)

	fmt.Println("\n=== Масив після додавання ===")
	for i, p := range people {
		fmt.Println(i+1, "|", p.name, "|", p.address, "|", p.age)
	}
}
