package main

import (
	"fmt"
	"math"
)

func task3() {
	a := 0.75
	b := 1.19
	c := -2.5

	fmt.Println("┌──────────┬────────────────┐")
	fmt.Printf("│ %-8s │ %-14s │\n", "x", "y")
	fmt.Println("├──────────┼────────────────┤")

	for i := 0; i <= 20; i++ {
		x := float64(i) * 0.1
		var y float64

		if x < 0.5 {
			y = a*x + b*math.Cos(x)
			fmt.Printf("│ %8.1f │ %14.3f │\n", x, y)
		} else if x < 1 {
			y = b*x*x + c*math.Sin(2*x)
			fmt.Printf("│ %8.1f │ %14.3f │\n", x, y)
		} else {
			fmt.Printf("│ %8.1f │ %14s │\n", x, "не визначено")
		}
	}

	fmt.Println("└──────────┴────────────────┘")
}
