package resample

import "math"

const mostSamplesForRanking = 1 << 16

// StrideForRanking - 順位付け用の標本がすべての列と行を均等に通る最小の間隔を返す。
// 均等に通らないと、ノイズの格子と標本間隔が揃う解像度で順位が全ピクセルの分布から偏る。
func StrideForRanking(width, height int) int {
	pixelsPerSample := float64(width*height) / mostSamplesForRanking
	return smallestCoprime(width, int(math.Ceil(pixelsPerSample)))
}

func smallestCoprime(number, atLeast int) int {
	candidate := atLeast
	for greatestCommonDivisor(number, candidate) > 1 {
		candidate++
	}
	return candidate
}

func greatestCommonDivisor(a, b int) int {
	for b > 0 {
		a, b = b, a%b
	}
	return a
}
