package output

import "testing"

func TestFormatCredits(t *testing.T) {
	cases := map[int]string{
		-5: "0 credits", 0: "0 credits", 1: "1 credit", 2: "2 credits", 120: "120 credits", 1000: "1,000 credits", 12000: "12,000 credits",
		1_234_567: "1,234,567 credits",
	}
	for credits, want := range cases {
		t.Run("writes "+want, func(t *testing.T) {
			if got := FormatCredits(credits); got != want {
				t.Fatalf("FormatCredits(%d) = %q", credits, got)
			}
		})
	}
}

func TestThousands(t *testing.T) {
	cases := map[int]string{0: "0", 999: "999", 1000: "1,000", 12345: "12,345", 1234567: "1,234,567", -1500: "-1,500"}
	for n, want := range cases {
		t.Run("writes "+want, func(t *testing.T) {
			if got := FormatThousands(n); got != want {
				t.Fatalf("got %q", got)
			}
		})
	}
}
