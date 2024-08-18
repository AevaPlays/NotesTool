package utils

const (
	resetCode   = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
)

func Red(s string) string {
	s = colorRed + s + resetCode
	return s
}
func Green(s string) string {
	s = colorGreen + s + resetCode
	return s
}
func Yellow(s string) string {
	s = colorYellow + s + resetCode
	return s
}
