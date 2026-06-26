package main

import (
	"fmt"
	"math"
	"strconv"
)

func binToDec(inp string) int {
	var binSum int
	pos := 0.0
	var dig string
	for i := len(inp) - 1; i >= 0; i-- {
		dig = string(inp[i])
		newDig, err := strconv.Atoi(dig)
		if err != nil {
			return -1
		}
		binSum = binSum + (newDig * int(math.Pow(2, pos)))
		pos++
	}

	return binSum
}

func main() {
	var input string

	fmt.Println("Enter a binary nunber:")
	fmt.Scan(&input)
	if len(string(input)) > 8 {
		fmt.Println("Invalid input. Limit of 8 characters for binary")
		return
	}
	for _, s := range input {
		if string(s) != "1" && string(s) != "0" {
			fmt.Println("Invalid input. User should enter only binary numbers")
			return
		}
	}

	dec := binToDec(input)

	fmt.Printf("Binary number: %s  decimal equivalent: %d\n", input, dec)

}
