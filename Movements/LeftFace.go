package Movements

import "Rubik/DataStructure"

func RotateLeftClockwise(cube *DataStructure.Cube) {
	temp := [3]DataStructure.ColorsEnum{
		DataStructure.GetSticker(cube.Front, 0),
		DataStructure.GetSticker(cube.Front, 3),
		DataStructure.GetSticker(cube.Front, 6),
	}

	cube.Front = DataStructure.SetSticker(cube.Front, 0, DataStructure.GetSticker(cube.Down, 0))
	cube.Front = DataStructure.SetSticker(cube.Front, 3, DataStructure.GetSticker(cube.Down, 3))
	cube.Front = DataStructure.SetSticker(cube.Front, 6, DataStructure.GetSticker(cube.Down, 6))

	cube.Down = DataStructure.SetSticker(cube.Down, 0, DataStructure.GetSticker(cube.Back, 0))
	cube.Down = DataStructure.SetSticker(cube.Down, 3, DataStructure.GetSticker(cube.Back, 3))
	cube.Down = DataStructure.SetSticker(cube.Down, 6, DataStructure.GetSticker(cube.Back, 6))

	cube.Back = DataStructure.SetSticker(cube.Back, 0, DataStructure.GetSticker(cube.Up, 0))
	cube.Back = DataStructure.SetSticker(cube.Back, 3, DataStructure.GetSticker(cube.Up, 3))
	cube.Back = DataStructure.SetSticker(cube.Back, 6, DataStructure.GetSticker(cube.Up, 6))

	cube.Up = DataStructure.SetSticker(cube.Up, 0, temp[0])
	cube.Up = DataStructure.SetSticker(cube.Up, 3, temp[1])
	cube.Up = DataStructure.SetSticker(cube.Up, 6, temp[2])

	cube.Left = RotateFaceClockwise(cube.Left)
}

func RotateLeftCounterClockwise(cube *DataStructure.Cube) {
	temp := [3]DataStructure.ColorsEnum{
		DataStructure.GetSticker(cube.Back, 0),
		DataStructure.GetSticker(cube.Back, 3),
		DataStructure.GetSticker(cube.Back, 6),
	}

	cube.Back = DataStructure.SetSticker(cube.Back, 0, DataStructure.GetSticker(cube.Down, 0))
	cube.Back = DataStructure.SetSticker(cube.Back, 3, DataStructure.GetSticker(cube.Down, 3))
	cube.Back = DataStructure.SetSticker(cube.Back, 6, DataStructure.GetSticker(cube.Down, 6))

	cube.Up = DataStructure.SetSticker(cube.Up, 0, temp[0])
	cube.Up = DataStructure.SetSticker(cube.Up, 3, temp[1])
	cube.Up = DataStructure.SetSticker(cube.Up, 6, temp[2])

	cube.Front = DataStructure.SetSticker(cube.Front, 0, DataStructure.GetSticker(cube.Up, 0))
	cube.Front = DataStructure.SetSticker(cube.Front, 3, DataStructure.GetSticker(cube.Up, 3))
	cube.Front = DataStructure.SetSticker(cube.Front, 6, DataStructure.GetSticker(cube.Up, 6))

	cube.Down = DataStructure.SetSticker(cube.Down, 0, DataStructure.GetSticker(cube.Front, 0))
	cube.Down = DataStructure.SetSticker(cube.Down, 3, DataStructure.GetSticker(cube.Front, 3))
	cube.Down = DataStructure.SetSticker(cube.Down, 6, DataStructure.GetSticker(cube.Front, 6))

	cube.Left = RotateFaceCounterClockwise(cube.Left)
}
