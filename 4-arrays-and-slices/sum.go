package arraysandslices

func Sum(numbers []int) int {
	sum := 0
	for _, number := range numbers {
		sum += number
	}
	return sum
}

func SumAll(numbersToSum ...[]int) []int {
	result := make([]int, 0)
	for _, numbers := range numbersToSum {
		temp := 0
		for _, number := range numbers {
			temp += number
		}
		result = append(result, temp)
	}
	return result
}
