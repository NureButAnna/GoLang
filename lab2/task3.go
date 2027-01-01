package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const size = 3

type Matrix interface {
	Input()
	Fill()
	Print()
}

type PowerMatrix struct {
	b [size]float64
	m [size][size]float64
}

func (p *PowerMatrix) Input() {
	for i := 0; i < size; i++ {
		p.b[i] = readFloat(fmt.Sprintf("b%d = ", i+1))
	}
}

func (p *PowerMatrix) Fill() {
	k := 0

	for s := 2*size - 2; s >= 0; s-- {
		for t := 0; t < size; t++ {
			i := t
			if s%2 == 0 {
				i = size - 1 - t
			}
			j := s - i
			if j >= 0 && j < size {
				p.m[i][j] = math.Pow(p.b[k%size], float64(k/size+1))
				k++
			}
		}
	}
}

func (p *PowerMatrix) Print() {
	line := strings.Repeat("─", size*12+2)

	fmt.Println("\nМатриця:")
	fmt.Println("┌" + line + "┐")
	for i := 0; i < size; i++ {
		fmt.Print("│")
		for j := 0; j < size; j++ {
			value := math.Round(p.m[i][j]*100) / 100
			fmt.Printf("%12s", strconv.FormatFloat(value, 'f', -1, 64))
		}
		fmt.Println("  │")
	}
	fmt.Println("└" + line + "┘")
}

func task3() {
	var matrix Matrix = &PowerMatrix{}
	fmt.Printf("Побудова матриці %dx%d із чисел b1...b%d та їхніх степенів.\n", size, size, size)
	fmt.Printf("\nВведіть %d числа:\n", size)

	matrix.Input()
	matrix.Fill()
	matrix.Print()
}
