func productExceptSelf(nums []int) []int {
	products := make([]int, len(nums))
	for i := range products{
		products[i] = 1
	}
	
	prefix := 1
	for i := 0; i < len(nums); i ++ {
		products[i] = prefix
		prefix *= nums[i]
	}

	postfix := 1
	for i := len(nums) - 1; i >=0; i--{
		products[i] *= postfix
		postfix *= nums[i]
	}

	return products
}


func getPrefixProducts(nums []int, left, right int) []int{
	products := make([]int, len(nums))

	total := 1
	if left < right {
		for i := left; i < right; i++ {
			total *= nums[i]
			products[i] = total
		}
	}else{
		for i := left - 1; i >= 0; i-- {
			total *= nums[i]
			products[i] = total
		}
	}

	return products
}
