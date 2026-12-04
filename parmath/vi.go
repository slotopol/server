package parmath

// Volatility Index Class with 3 gradations (Bulgarian school)
func VIclass3(σ float64) int {
	switch {
	case σ < 3.5:
		return 1
	case σ < 6.5:
		return 2
	default:
		return 3
	}
}

// Volatility Index Class with 5 gradations (Swedish school)
func VIclass5(σ float64) int {
	switch {
	case σ < 2.5:
		return 1 // low
	case σ < 3.5:
		return 2 // low-mid
	case σ < 5.0:
		return 3 // medium
	case σ < 8.0:
		return 4 // mid-high
	default:
		return 5 // high
	}
}

var VIname3 = map[int]string{
	1: "Low",
	2: "Medium",
	3: "High",
}

var VIname5 = map[int]string{
	1: "Low",
	2: "Medium-Low",
	3: "Medium",
	4: "Medium-High",
	5: "High",
}
