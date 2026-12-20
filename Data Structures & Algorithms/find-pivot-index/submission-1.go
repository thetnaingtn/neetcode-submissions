func pivotIndex(nums []int) int {
	prefixLeft := getPrefix(nums, 0, len(nums) - 1)
	prefixRight := getPrefix(nums, len(nums) - 1, 0)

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

func getPrefix(nums []int, left, right int) []int{
	prefix := make([]int, len(nums))

	total := 0

	if left < right {
		for i := 0; i <= right; i++ {
			total += nums[i]
			prefix[i] = total
		}
	}else {
		for i := left; i >=0; i-- {
			total += nums[i]
			prefix[i] = total
		}
	}

	return prefix
}
