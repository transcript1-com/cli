package output

import (
	"errors"
	"strings"

	"github.com/transcript1-com/cli/internal/api"
)

func ErrorLine(input string, err error) string {
	prefix := "transcript1: " + input + ": "
	if err == nil {
		return prefix + "failed"
	}

	var apiErr *api.Error
	if !errors.As(err, &apiErr) {
		return prefix + err.Error()
	}

	step := NextStep(apiErr)
	detail := buildErrorDetail(apiErr)
	if detail == "" {
		return prefix + apiErr.Code + ": " + step
	}

	return prefix + apiErr.Code + ": " + detail + ". " + step
}

func addHint(line, hint string) string {
	if hint == "" {
		return line
	}

	return line + "; " + hint
}

func buildErrorDetail(e *api.Error) string {
	if e.Code == api.CodeInsufficientCredits {
		if detail := buildCreditsDetail(e); detail != "" {
			return detail
		}
	}

	return strings.TrimRight(strings.TrimSpace(e.Message), ".")
}

func buildCreditsDetail(e *api.Error) string {
	needed, hasNeeded := e.Details["credits_needed"].(float64)
	remaining, hasRemaining := e.Details["credits_remaining"].(float64)
	if !hasRemaining {
		return ""
	}

	left := FormatThousands(max(int(remaining), 0)) + " left"
	if !hasNeeded {
		return "Not enough credits: " + left
	}

	return "Not enough credits: " + FormatThousands(int(needed)) + " needed, " + left
}
