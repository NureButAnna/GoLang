package main

import "fmt"

type StringProcessor interface {
	RemoveVowels() string
}

type Text struct {
	value string
}

func (t Text) isVowel(r rune) bool {
	vowels := "аеєиіїоуюяАЕЄИІЇОУЮЯaeiouyAEIOUY"

	for _, v := range vowels {
		if r == v {
			return true
		}
	}

	return false
}

func (t Text) RemoveVowels() string {
	var result string

	for _, r := range t.value {
		if !t.isVowel(r) {
			result += string(r)
		}
	}

	return result
}

func processString(p StringProcessor) string {
	return p.RemoveVowels()
}

func task4() {
	input := readLine("Введіть рядок: ")

	text := Text{value: input}

	result := processString(text)

	fmt.Println("Рядок без голосних літер:", result)
}
