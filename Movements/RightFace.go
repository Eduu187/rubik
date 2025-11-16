package Movements

import "Rubik/DataStructure"

func RotateRightClockwise(cube *DataStructure.Cube) {
	temp := [3]DataStructure.ColorsEnum{
		DataStructure.GetSticker(cube.Front, 2),
		DataStructure.GetSticker(cube.Front, 5),
		DataStructure.GetSticker(cube.Front, 8),
	}

	cube.Front = DataStructure.SetSticker(cube.Front, 2, DataStructure.GetSticker(cube.Down, 2))
	cube.Front = DataStructure.SetSticker(cube.Front, 5, DataStructure.GetSticker(cube.Down, 5))
	cube.Front = DataStructure.SetSticker(cube.Front, 8, DataStructure.GetSticker(cube.Down, 8))

	cube.Down = DataStructure.SetSticker(cube.Down, 2, DataStructure.GetSticker(cube.Back, 2))
	cube.Down = DataStructure.SetSticker(cube.Down, 5, DataStructure.GetSticker(cube.Back, 5))
	cube.Down = DataStructure.SetSticker(cube.Down, 8, DataStructure.GetSticker(cube.Back, 8))

	cube.Back = DataStructure.SetSticker(cube.Back, 2, DataStructure.GetSticker(cube.Up, 2))
	cube.Back = DataStructure.SetSticker(cube.Back, 5, DataStructure.GetSticker(cube.Up, 5))
	cube.Back = DataStructure.SetSticker(cube.Back, 8, DataStructure.GetSticker(cube.Up, 8))

	cube.Up = DataStructure.SetSticker(cube.Up, 2, temp[0])
	cube.Up = DataStructure.SetSticker(cube.Up, 5, temp[1])
	cube.Up = DataStructure.SetSticker(cube.Up, 8, temp[2])

	cube.Right = RotateFaceClockwise(cube.Right)
}

func RotateRightCounterClockwise(cube *DataStructure.Cube) {
	temp := [3]DataStructure.ColorsEnum{
		DataStructure.GetSticker(cube.Back, 8),
		DataStructure.GetSticker(cube.Back, 5),
		DataStructure.GetSticker(cube.Back, 2),
	}

	cube.Back = DataStructure.SetSticker(cube.Back, 8, DataStructure.GetSticker(cube.Down, 8))
	cube.Back = DataStructure.SetSticker(cube.Back, 5, DataStructure.GetSticker(cube.Down, 5))
	cube.Back = DataStructure.SetSticker(cube.Back, 2, DataStructure.GetSticker(cube.Down, 2))

	cube.Up = DataStructure.SetSticker(cube.Up, 8, temp[0])
	cube.Up = DataStructure.SetSticker(cube.Up, 5, temp[1])
	cube.Up = DataStructure.SetSticker(cube.Up, 2, temp[2])

	cube.Front = DataStructure.SetSticker(cube.Front, 8, DataStructure.GetSticker(cube.Up, 8))
	cube.Front = DataStructure.SetSticker(cube.Front, 5, DataStructure.GetSticker(cube.Up, 5))
	cube.Front = DataStructure.SetSticker(cube.Front, 2, DataStructure.GetSticker(cube.Up, 2))

	cube.Down = DataStructure.SetSticker(cube.Down, 8, DataStructure.GetSticker(cube.Front, 8))
	cube.Down = DataStructure.SetSticker(cube.Down, 5, DataStructure.GetSticker(cube.Front, 5))
	cube.Down = DataStructure.SetSticker(cube.Down, 2, DataStructure.GetSticker(cube.Front, 2))

	cube.Right = RotateFaceCounterClockwise(cube.Right)
}
