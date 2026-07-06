package validator

func IsSmallerThan(minValue int, number int) bool {
	return number < minValue
}

func IsBiggerThan(maxValue int, number int) bool {
	return number > maxValue
}
