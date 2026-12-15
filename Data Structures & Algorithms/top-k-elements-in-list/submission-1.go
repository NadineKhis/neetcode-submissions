import (
	"fmt"
	"sort"
)

func topKFrequent(nums []int, k int) []int {
	m := make(map[int]int)

	for _, v := range nums {
		m[v]++
	}
	
	arr := make([][]int, len(nums) + 1)

	for num, cnt := range m {
		arr[cnt] = append(arr[cnt], num)
	}

	res := []int{}
	for i := len(arr) - 1; i > 0; i-- {
		for _, num := range arr[i] {
			res = append(res, num)
			if len(res) == k {
				return res
			}
		}
	}
	return res
}
