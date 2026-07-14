package math

func GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}

func LCM(values []int) int {
	if len(values) == 0 {
		return 1
	}
	result := values[0]
	for i := 1; i < len(values); i++ {
		if result == 0 || values[i] == 0 {
			return 0
		}
		result = result / GCD(result, values[i]) * values[i]
	}
	if result < 0 {
		return -result
	}
	return result
}
