package main

import (
	"Rubik/DataStructure"
	"fmt"
)

func main() {
	var face uint64

	colors := []DataStructure.ColorsEnum{
		DataStructure.White, //byte0
		DataStructure.Yellow,
		DataStructure.Orange,
		DataStructure.Red,
		DataStructure.Green,
		DataStructure.Blue,
		DataStructure.Yellow,
		DataStructure.White, //byte7
	}

	for i, color := range colors {
		face |= uint64(color) << (8 * i)
		fmt.Printf("%064b\n", face)
	}

	var result DataStructure.ColorsEnum = GetSticker(face, 4)
	fmt.Printf("Result: %064b\n", result)
	fmt.Printf("Result: %d\n", result)
	fmt.Printf("Result value: %v\n", result)
}
