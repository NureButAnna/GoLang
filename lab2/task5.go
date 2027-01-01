package main

import (
	"fmt"
	"unicode"
)

type StringCollectionProcessor interface {
	FindIndexes() []int
	ProcessStrings() []string
}

type StringCollection struct {
	items []string
}

func (sc StringCollection) contains(s, fragment string) bool {
	a := []rune(s)
	b := []rune(fragment)

	if len(b) == 0 || len(b) > len(a) {
		return false
	}

	for i := 0; i <= len(a)-len(b); i++ {
		found := true

		for j := 0; j < len(b); j++ {
			if unicode.ToLower(a[i+j]) != unicode.ToLower(b[j]) {
				found = false
				break
			}
		}

		if found {
			return true
		}
	}

	return false
}

func (sc StringCollection) FindIndexes() []int {
	var indexes []int

	if len(sc.items) == 0 {
		return indexes
	}

	fragment := sc.items[0]

	for i, s := range sc.items {
		if sc.contains(s, fragment) {
			indexes = append(indexes, i+1)
		}
	}

	return indexes
}

func (sc StringCollection) removeSpacesAndFragment(s, fragment string) string {
	a := []rune(s)
	b := []rune(fragment)

	var result []rune

	for i := 0; i < len(a); {
		found := len(b) > 0 && i+len(b) <= len(a)

		if found {
			for j := 0; j < len(b); j++ {
				if unicode.ToLower(a[i+j]) != unicode.ToLower(b[j]) {
					found = false
					break
				}
			}
		}

		if found {
			i += len(b)
		} else {
			if !unicode.IsSpace(a[i]) {
				result = append(result, a[i])
			}
			i++
		}
	}

	return string(result)
}

func (sc StringCollection) ProcessStrings() []string {
	var result []string

	if len(sc.items) == 0 {
		return result
	}

	fragment := sc.items[0]

	for _, s := range sc.items {
		if sc.contains(s, fragment) {
			processed := sc.removeSpacesAndFragment(s, fragment)
			result = append(result, processed)
		}
	}

	return result
}

func task5() {
	n := readInt("Введіть кількість рядків: ")

	if n < 1 || n > 100 {
		fmt.Println("Кількість рядків повинна бути від 1 до 100.")
		return
	}

	text := make([]string, n)

	fmt.Println("Введіть рядки:")

	for i := 0; i < n; i++ {
		text[i] = readLine(fmt.Sprintf("Рядок %d: ", i+1))
	}

	var processor StringCollectionProcessor = StringCollection{
		items: text,
	}

	indexes := processor.FindIndexes()

	result := processor.ProcessStrings()

	fmt.Printf("Шуканий фрагмент: \"%s\"\n", text[0])
	fmt.Println("Номери рядків, що містять фрагмент:", indexes)

	if len(indexes) == 1 {
		fmt.Println("В інших рядках фрагмент не знайдено.")
		return
	}

	fmt.Println("Рядки без пробілів і фрагмента:")

	for i, s := range result {
		fmt.Printf("%d: \"%s\" -> \"%s\"\n", indexes[i], text[indexes[i]-1], s)
	}
}
