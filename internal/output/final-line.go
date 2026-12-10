package output

import (
	"strings"

	"github.com/transcript1-com/cli/internal/batch"
)

func buildFinalText(res batch.Result) (text, color string) {
	switch res.Status {
	case batch.Done:
		return buildDoneText(res), green
	case batch.Skipped:
		if res.File == "" {
			return "skipped (already exists)", ""
		}

		return "skipped (already exists: " + res.File + ")", ""
	case batch.SkippedCredits:
		return "skipped (out of credits)", ""
	case batch.StillRunning:
		if res.T == nil {
			return "still running", yellow
		}

		if res.T.ID == "" {
			return "still running", yellow
		}

		return "still running (" + res.T.ID + ")", yellow
	case batch.Interrupted:
		return "interrupted", yellow
	}

	return "", ""
}

func isReused(res batch.Result) bool {
	if res.T == nil {
		return false
	}

	return res.T.Reused
}

func buildCostText(res batch.Result) string {
	if isReused(res) {
		return "reused"
	}

	return FormatCredits(getBilledCredits(res))
}

func buildDoneText(res batch.Result) string {
	parts := []string{"done", buildCostText(res)}

	if res.File != "" {
		parts = append(parts, res.File)
	}

	return strings.Join(parts, " · ")
}

func getBilledCredits(res batch.Result) int {
	if res.T == nil || res.T.Reused || res.T.BilledCredits == nil {
		return 0
	}

	return *res.T.BilledCredits
}
