package helpers

func GetCorrectVideoLengthString(length int) string {
	if length == 1525 {
		return "15 to 25"
	} else if length == 2030 {
		return "20 to 30"
	} else if length == 3040 {
		return "30 to 40"
	} else if length == 4050 {
		return "40 to 50"
	} else {
		// return default option
		return "15 to 25"
	}

}
