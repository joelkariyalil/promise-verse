package randgen

import (
	"math/rand/v2"
)

func GenerateRandIndex(length int) int {
	if length <= 0 {
		return 0
	}

	//nolint:gosec // G404: verse selection isn't security-sensitive
	return rand.IntN(length)
}
