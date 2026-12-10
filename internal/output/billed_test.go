package output

import "testing"

func TestFormatSeconds(t *testing.T) {
	cases := map[int]string{
		-5: "0 min", 0: "0 min", 5: "5 s", 35: "35 s", 60: "1 min", 755: "12 min 35 s", 59905: "998 min 25 s", 60000: "1,000 min", 74_074_000: "1,234,566 min 40 s",
	}
	for seconds, want := range cases {
		t.Run("writes "+want, func(t *testing.T) {
			if got := FormatSeconds(seconds); got != want {
				t.Fatalf("FormatSeconds(%d) = %q", seconds, got)
			}
		})
	}
}

func TestThousands(t *testing.T) {
	cases := map[int]string{0: "0", 999: "999", 1000: "1,000", 12345: "12,345", 1234567: "1,234,567", -1500: "-1,500"}
	for n, want := range cases {
		t.Run("writes "+want, func(t *testing.T) {
			if got := formatThousands(n); got != want {
				t.Fatalf("got %q", got)
			}
		})
	}
}
