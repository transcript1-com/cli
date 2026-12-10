package output

import (
	"errors"
	"math"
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
	if e.Code == api.CodeInsufficientMinutes {
		if detail := buildMinutesDetail(e); detail != "" {
			return detail
		}
	}

	return strings.TrimRight(strings.TrimSpace(e.Message), ".")
}

func buildMinutesDetail(e *api.Error) string {
	needed, hasNeeded := detailSeconds(e.Details, "needed")
	remaining, hasRemaining := detailSeconds(e.Details, "remaining")
	if !hasRemaining {
		return ""
	}

	if !hasNeeded {
		return FormatSeconds(remaining) + " remaining"
	}

	return FormatSeconds(needed) + " needed, " + FormatSeconds(remaining) + " remaining"
}

// detailSeconds reads seconds_<name>, or minutes_<name> from servers that only send whole minutes.
func detailSeconds(details map[string]any, name string) (int, bool) {
	if seconds, ok := details["seconds_"+name].(float64); ok {
		return int(math.Ceil(seconds)), true
	}

	if minutes, ok := details["minutes_"+name].(float64); ok {
		return int(math.Ceil(minutes * 60)), true
	}

	return 0, false
}
