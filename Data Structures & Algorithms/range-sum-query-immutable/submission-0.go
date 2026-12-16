type NumArray struct {
    prefixSums []int
}


func Constructor(nums []int) NumArray {
	var prefixSums []int

	total := 0
	for _, num := range nums{
		total += num
		prefixSums = append(prefixSums, total)
	}

	return NumArray{
		prefixSums: prefixSums,
	}
}


func (this *NumArray) SumRange(left int, right int) int {
    var prefixLeft, prefixRight int

	if left == 0{
		prefixLeft = 0
	}else{
		prefixLeft = this.prefixSums[left - 1]
	}

	prefixRight = this.prefixSums[right]


	return prefixRight - prefixLeft
}


/**
 * Your NumArray object will be instantiated and called as such:
 * obj := Constructor(nums);
 * param_1 := obj.SumRange(left,right);
 */