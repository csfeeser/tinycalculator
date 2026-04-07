package main

import (
	"fmt"
	"log"

	"calculator-break-lab/calc"
)

func main() {
	result, err := calc.Calculate("add", 8, 4)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("8 + 4 = %d\n", result)
	fmt.Printf("Is 12 even? %t\n", calc.IsEven(result))
}
