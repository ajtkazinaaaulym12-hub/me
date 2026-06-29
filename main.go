package piscine

import "fmt"

func QuadA(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}
	for i := 1; i <= y; i++ {
		for r := 1; r <= x; r++ {
			if (i == 1 || i == y) && (r == 1 || r == x) {
				fmt.Print("o")
			} else if (i == 1 || i == y) && (r != 1 && r != x) {
				fmt.Print("-")
			} else if (i != 1 && i != y) && (r == 1 || r == x) {
				fmt.Print("|")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
