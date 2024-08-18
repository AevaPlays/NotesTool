package utils

func Reverse(message string) string {
	res := ""
	for _, ch := range message {
		res = string(ch) + res
	}
	return res
}
