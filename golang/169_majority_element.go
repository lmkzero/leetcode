package golang

func majorityElement(nums []int) int {
	counter, res := 0, 0
	for _, v := range nums {
		if counter == 0 {
			res = v
			counter++
			continue
		}
		if res == v {
			counter++
		} else {
			counter--
		}
	}
	return res
}
