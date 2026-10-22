package slicealias

func AppendWithCapGreater(s []int, val int) []int {
	return append(s, val)
}

func AppendWithCapEqual(s []int, val int) []int {
	return append(s, val)
}

func DemonstrateCallerView() (capGreaterCallerLen int, capEqualCallerLen int) {
	s1 := make([]int, 2, 5)
	s1[0] = 1
	s1[1] = 2
	_ = AppendWithCapGreater(s1, 3)
	capGreaterCallerLen = len(s1)
	s2 := make([]int, 3, 3)
	s2[0] = 1
	s2[1] = 2
	s2[2] = 3
	_ = AppendWithCapEqual(s2, 4)
	capEqualCallerLen = len(s2)

	return
}

func AppendInPlace(s []int, val int) {

	s = append(s, val)
	_ = s
}

func AppendAndReturn(s []int, val int) []int {
	return append(s, val)
}
