package DataStructure

type ColorsEnum uint8

const (
	White = iota
	Yellow
	Blue
	Red
	Green
	Orange
)

func (color ColorsEnum) String() string {
	switch color {
	case White:
		return "White"
	case Yellow:
		return "Yellow"
	case Blue:
		return "Blue"
	case Red:
		return "Red"
	case Green:
		return "Green"
	case Orange:
		return "Orange"
	default:
		return "Unknown"
	}
}

func GetSticker(face uint64, index int) ColorsEnum {
	return ColorsEnum((face >> (8 * index)) & 0xFF)
}

func SetSticker(face uint64, index int, color ColorsEnum) uint64 {
	mask := uint64(0xFF) << (8 * index)
	face &= ^mask

	face |= uint64(color) << (8 * index)
}
