package stats

// import "math"

func CalculateWPM(total, seconds int) int {
	wpm := (total / 5) * 6
	return wpm
}

func CalculateAccuracy(total, incorrect int) int {
	accuracy := float64(total-incorrect) / float64(total) * 100
	return int(accuracy)
}

// func roundToPrecision(value float64, precision int) float64 {
// 	ratio := math.Pow(10, float64(precision))
// 	return math.Round(value*ratio) / ratio
// }
