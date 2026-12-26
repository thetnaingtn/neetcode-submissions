func productExceptSelf(nums []int) []int {
	products := make([]int, 0, len(nums))
	leftProducts := getPrefixProducts(nums, 0, len(nums))
	rightProducts := getPrefixProducts(nums, len(nums), 0)

	for i := 0; i < len(nums); i++ {
		left := 1
		if i > 0 {
			left = leftProducts[i - 1]
		}

		right := 1
		if i != len(nums) - 1 {
			right = rightProducts[i+1]
		}

		products = append(products, left * right)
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
