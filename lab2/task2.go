package main

import "fmt"

type Expression struct {
	x, y float64
}

func sign(x float64) int {
	if x < 0 {
		return -1
	} else if x > 0 {
		return 1
	}
	return 0
}

func (e *Expression) Input() {
	e.x = readFloat("Введіть x: ")
	e.y = readFloat("Введіть y: ")
}

func (e *Expression) Calculate(z *int) {
	*z = (sign(e.x) + sign(e.y)) * sign(e.x+e.y)
}

func task2() {
	var e Expression
	var z int

	fmt.Println("Обчислення виразу z = (sign(x) + sign(y)) * sign(x + y)")

	e.Input()
	e.Calculate(&z)

	fmt.Printf("z = (sign(%g) + sign(%g)) * sign(%.6g) = (%d + %d) * %d = %d\n",
		e.x, e.y, e.x+e.y, sign(e.x), sign(e.y), sign(e.x+e.y), z)
}
