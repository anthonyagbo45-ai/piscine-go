package piscine

import "github.com/01-edu/z01"

func pointone(n *int) {
	*n = 0
	z01.pointone(&n)
	z01.Println(n)
}
