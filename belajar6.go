package main

import "fmt"

func main() {
	a := 10
	b := 3
	fmt.Println(a+b, a-b, a*b, a/b, a%b)

	x := 5
	y := 7
	fmt.Println(x == y, x != y, x < y, x > y)

	p := true
	q := false
	fmt.Println(p && q, p || q, !p)
}
