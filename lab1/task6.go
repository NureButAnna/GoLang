package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func task6() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Введіть, будь ласка, будь-яке речення: ")

	if scanner.Scan() {
		sentence := scanner.Text()
		words := strings.Fields(sentence)
		found := false

		for _, word := range words {
			cleanWord := strings.Trim(word, ".,!?;:\"'()")

			if strings.ContainsAny(cleanWord, "ьЬ") {
				fmt.Println(cleanWord)
				found = true
			}
		}

		if !found {
			fmt.Println("Слів із м'яким знаком не знайдено.")
		}
	}
}
