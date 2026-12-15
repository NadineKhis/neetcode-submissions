import (
	"fmt"

	"sort"
)

func topKFrequent(nums []int, k int) []int {
	m := make(map[int]int)

	for _, v := range nums {
		m[v]++
	}
	
	arr := make([][2]int, 0, len(m))
	for num, cnt := range m {
		arr = append(arr, [2]int{cnt, num})
	}
	sort.Slice(arr, func(i, j int) bool {
		return arr[i][0] > arr[j][0]
	})
	res := make([]int, k)

	for i:=0; i < k; i++ {
		res[i] = arr[i][1]
	}
	return res
}
