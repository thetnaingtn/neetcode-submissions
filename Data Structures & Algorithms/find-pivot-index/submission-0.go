import "slices"

func pivotIndex(nums []int) int {
	prefixLeft := getPrefix(nums)
	slices.Reverse(nums)
	prefixRight := getPrefix(nums)
	slices.Reverse(prefixRight)

	for i := range nums {
		left := 0
		if i > 0 {
			left = prefixLeft[i - 1]
		}

		right := 0
		
		if i < len(nums) - 1{
			right = prefixRight[i + 1]
		}

		if left == right {
			return i
		}
	}


	return -1
}

func getPrefix(nums []int) []int{
	prefix := make([]int, 0, len(nums))

	total := 0
	for _, num := range nums {
		total +=num
		prefix = append(prefix, total)
	}

	return prefix
}
