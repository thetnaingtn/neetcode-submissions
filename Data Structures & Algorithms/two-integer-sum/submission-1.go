func twoSum(nums []int, target int) []int {
    seem := make(map[int]int)

	for i,v := range nums {
		if idx, ok := seem[v]; ok {
			return []int{idx, i}
		}
		num1 := target - v
		seem[num1] = i
	}

	return []int{}
}
