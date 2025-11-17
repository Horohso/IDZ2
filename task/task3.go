package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("./docs/in3.dat")
	if err != nil {
		fmt.Printf("ошибка чтения файла %v/n", err)
		return
	}

	parts := strings.Split(strings.TrimSpace(string(data)), " ")
	if len(parts) != 3 {
		fmt.Printf("ошибка ожидания 3 чисел %v/n", err)
		return
	}

	b, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		fmt.Printf("ошибка перевода числа %v/n", err)
		return
	}
	q, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		fmt.Printf("ошибка перевода числа %v/n", err)
		return
	}
	n, err := strconv.Atoi(parts[2])
	if err != nil || n < 0 {
		fmt.Printf("ошибка перевода числа %v/n", err)
		return
	}

	var sum float64
	if q == 1.0 {
		sum = b * float64(n)
	} else {
		qn := math.Pow(q, float64(n))
		sum = b * (1 - qn) / (1 - q)
	}

	err = os.WriteFile("./docs/out3.dat", []byte(fmt.Sprintf("%.6f", sum)), 0644)
	if err != nil {
		fmt.Printf("ошибка записи числа %v/n", err)
		return
	}

}
