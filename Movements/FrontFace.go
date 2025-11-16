package Movements

import (
	"Rubik/DataStructure"
	"fmt"
)

// RotateFrontClockwise F movement
func RotateFrontClockwise(face uint64) uint64 {
	stickers := make([]DataStructure.ColorsEnum, 9)

	for i := 0; i < 9; i++ {
		stickers[i] = DataStructure.GetSticker(face, i)
	}

	rotated := []DataStructure.ColorsEnum{
		stickers[6], stickers[3], stickers[0],
		stickers[7], stickers[4], stickers[1],
		stickers[8], stickers[5], stickers[2],
	}

	var newFace uint64
	for i, color := range rotated {
		newFace |= uint64(color) << (8 * i)
	}

	fmt.Println("F")
	return newFace
}

/*
	0 1 2
	3 4 5
	6 7 8
*/

// RotateFrontCounterClockwise F' movement
func RotateFrontCounterClockwise(face uint64) uint64 {
	stickers := make([]DataStructure.ColorsEnum, 9)

	for i := 0; i < 9; i++ {
		stickers[i] = DataStructure.GetSticker(face, i)
	}

	rotated := []DataStructure.ColorsEnum{
		stickers[2], stickers[5], stickers[8],
		stickers[1], stickers[4], stickers[7],
		stickers[0], stickers[3], stickers[6],
	}

	var newFace uint64
	for i, color := range rotated {
		newFace |= uint64(color) << (8 * i)
	}

	fmt.Println("F'")
	return newFace
}
