package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("./docs/in2.dat")
	if err != nil {
		fmt.Printf("ошибка чтения файла")
		return
	}

	inputStr := strings.TrimSpace(string(data))
	a, err := strconv.ParseFloat(inputStr, 64)
	if err != nil {
		return
	}

	a2 := a * a
	a3 := a2 * a
	a6 := a3 * a3
	a12 := a6 * a6
	a15 := a12 * a3

	fmt.Println(a15)
}
