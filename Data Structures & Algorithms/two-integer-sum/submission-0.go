func twoSum(nums []int, target int) []int {
    m := make(map[int]int, len(nums))
	for i, v := range nums {
		m[v] = i
	}

	for i, v := range nums {
		n := target - v
		i2, ok := m[n]

		if ok == true && i != i2{
			return []int{i, i2}
		}
	}
	return []int{}
}
