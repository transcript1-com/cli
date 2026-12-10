package output

import (
	"strconv"
	"strings"
)

// FormatCredits writes billed credits and balances: "1 credit", "1,000 credits"; negatives are "0 credits".
func FormatCredits(credits int) string {
	credits = max(credits, 0)
	if credits == 1 {
		return "1 credit"
	}

	return FormatThousands(credits) + " credits"
}

func FormatThousands(n int) string {
	digits := strconv.Itoa(n)
	sign := ""
	if n < 0 {
		sign = "-"
		digits = digits[1:]
	}

	var b strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}

		b.WriteRune(digit)
	}

	return sign + b.String()
}
