type NumMatrix struct {
	prefix [][]int
}

func Constructor(matrix [][]int) NumMatrix {
	prefixM := [][]int{}

	for _, row := range matrix {
		prefix := make([]int,0, len(row))
		total := 0
		for _, col := range row {
			total += col
			prefix = append(prefix,total)
		}
		prefixM = append(prefixM, prefix)
	}

	fmt.Println(prefixM)
	return NumMatrix {	
		prefix: prefixM,
	}
}

func (this *NumMatrix) SumRegion(row1 int, col1 int, row2 int, col2 int) int {
	res := 0

	for i := row1; i <= row2; i++ {
		prefixRight := this.prefix[i][col2]
		prefixLeft := 0
		if col1 > 0 {
			prefixLeft = this.prefix[i][col1-1]
		}

		res += prefixRight - prefixLeft
	}

	return res
}

// Your NumMatrix object will be instantiated and called as such:
// obj := Constructor(matrix)
// param_1 := obj.SumRegion(row1,col1,row2,col2)
