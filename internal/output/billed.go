package output

import (
	"strconv"
	"strings"
)

// FormatSeconds writes billed time and balances: "35 s", "12 min 35 s", "1,000 min"; nothing is "0 min".
func FormatSeconds(seconds int) string {
	seconds = max(seconds, 0)
	minutes, rest := seconds/60, seconds%60
	if minutes == 0 && rest > 0 {
		return strconv.Itoa(rest) + " s"
	}

	text := formatThousands(minutes) + " min"
	if rest > 0 {
		text += " " + strconv.Itoa(rest) + " s"
	}

	return text
}

func formatThousands(n int) string {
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
