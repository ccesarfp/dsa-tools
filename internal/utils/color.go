package utils

import "fmt"

type color int

const (
	Green  color = 1
	Yellow color = 2
	Red    color = 3
	Grey   color = 4
	None   color = 0
)

func ApplyColor(color color, text string) string {
	return fmt.Sprintf(getColor(color), text)
}

func getColor(color color) string {
	switch color {
	case 1:
		return "\033[32m%v\033[0m"
	case 2:
		return "\033[33m%v\033[0m"
	case 3:
		return "\033[31m%v\033[0m"
	case 4:
		return "\033[90m%v\033[0m"
	default:
		return "%v"
	}
}
