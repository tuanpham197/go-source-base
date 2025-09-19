package random

import (
	"time"

	"golang.org/x/exp/rand"
)

func GenerateSixDigitOtp() int {
	// Seed the random number generator to ensure randomness
	rand.Seed(uint64(time.Now().UnixNano()))

	// Generate a random 6-digit number (100000 to 999999)
	return rand.Intn(900000) + 100000
}
