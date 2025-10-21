package trimatoipackage

func TrimAtoi(s string) int {
	neg := 1
	foundDigit := false
	result := 0

	for _, char := range s {
		if char == '-' && !foundDigit {
			neg = -1
		} else if char >= '0' && char <= '9' {
			foundDigit = true
			result = result*10 + int(char-'0')
		}
	}
	return result * neg
}
