package main

import (
	"fmt"
	"math"
)

func main() {
	var c, a float64 //гипотенуза и катет
	fmt.Scan(&c, &a)

	if c <= a || a <= 0 {
		fmt.Println("НЕ СУЩЕСТВУЕТ")
		return
	}

	b := math.Sqrt(c*c - a*a) // второй катет
	r := (a + b - c) / 2.0    // радиус вписанной окр-ти

	fmt.Println(b, r)
}
