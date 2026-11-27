package keno

// Combination, where `n` is total number of objects in the set,
// `k` is number of objects being chosen.
func Combin(n, k int) float64 {
	var mi, mj float64 = 1, 1
	var i, j float64 = float64(n), 1
	for range k {
		mi *= i
		mj *= j
		i--
		j++
	}
	return mi / mj
}

// Combination with n=80 & k=20.
var C_80_20 = Combin(80, 20)

// Probability of a cell at paytable win in keno game.
func KenoProb(n, k int) float64 {
	return Combin(n, k) * Combin(80-n, 20-k) / C_80_20
}
