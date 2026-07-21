package platforms

func ValidTick(next []int, curr []int) bool {
	for i := range min(len(next), len(curr)) {
		if next[i] != curr[i] {
			return next[i] > curr[i]
		}
	}

	return len(next) > len(curr)
}
