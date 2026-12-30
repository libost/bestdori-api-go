package api

import "strings"

// indexHelper maps a string to an index based on predefined cases. This function is case-insensitive and returns -1 for unrecognized strings.
//
// This function is capable of converting region codes, attribute names and song difficulties to their corresponding indices.
func indexHelper(str string) int {
	str = strings.ToLower(str)
	switch str {
	case "jp", "powerful", "easy":
		return 0
	case "en", "cool", "normal":
		return 1
	case "tw", "happy", "hard":
		return 2
	case "cn", "pure", "expert":
		return 3
	case "kr", "special":
		return 4
	default:
		return -1
	}
}

// regionHelper maps an index to a Region based on predefined cases.
//
// This function returns RegionUnknown for unrecognized indices.
func regionHelper(idx int) Region {
	switch idx {
	case 0:
		return RegionJP
	case 1:
		return RegionEN
	case 2:
		return RegionTW
	case 3:
		return RegionCN
	case 4:
		return RegionKR
	default:
		return RegionUnknown
	}
}

func difficultyHelper(idx string) Difficulty {
	switch idx {
	case "0":
		return DifficultyEasy
	case "1":
		return DifficultyNormal
	case "2":
		return DifficultyHard
	case "3":
		return DifficultyExpert
	case "4":
		return DifficultySpecial
	default:
		return ""
	}
}
