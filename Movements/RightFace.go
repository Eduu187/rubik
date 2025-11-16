package Movements

import "Rubik/DataStructure"

func RotateRightClockwise(cube *DataStructure.Cube) {
	temp := [3]DataStructure.ColorsEnum{
		DataStructure.GetSticker(cube.Front, 2),
		DataStructure.GetSticker(cube.Front, 5),
		DataStructure.GetSticker(cube.Front, 8),
	}

	cube.Front =
}
