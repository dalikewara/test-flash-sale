package common

func IsEmptyString(text string) bool {
	return len(text) < 1 || text == " "
}
