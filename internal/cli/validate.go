package cli

import (
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/transcript1-com/cli/internal/files"
	"github.com/transcript1-com/cli/internal/inputs"
)

const (
	sourceAuto     = "auto"
	sourceCaptions = "captions"
	sourceSTT      = "stt"

	errFormatTemplate      = "unknown format %q: use text, srt, vtt or json"
	errSourceTemplate      = "unknown source %q: use auto, captions or stt"
	errTranslateTemplate   = "--translate needs a two-letter language code like de, not %q"
	errTranslationTemplate = "unknown --translation %q: use both or only"
	errJobsTemplate        = "--jobs must be between %d and %d"
	errCaptionsTemplate    = "--source captions works with YouTube, X, TikTok, Bluesky, Dailymotion and LinkedIn links only, and %s is not one"
)

var translateCode = regexp.MustCompile(`^[a-z]{2}$`)

var (
	formats = []string{files.FormatText, files.FormatSRT, files.FormatVTT, files.FormatJSON}
	sources = []string{sourceAuto, sourceCaptions, sourceSTT}

	errTranslationAlone = errors.New("--translation works with --translate only")
	errNoInputs         = errors.New("no inputs: pass a supported public video link or a local file or folder")
	errTimestamps       = errors.New("--timestamps works with --format text only")
	errSpeakers         = errors.New("--speakers needs speech-to-text and cannot be used with --source captions")
)

func hasMisusedTimestamps(s *settings) bool {
	if !s.timestamps {
		return false
	}

	return s.format != files.FormatText
}

func hasMisusedSpeakers(s *settings) bool {
	if !s.speakers {
		return false
	}

	return s.source == sourceCaptions
}

func validateFlags(s *settings) error {
	if !slices.Contains(formats, s.format) {
		return fmt.Errorf(errFormatTemplate, s.format)
	}

	if !slices.Contains(sources, s.source) {
		return fmt.Errorf(errSourceTemplate, s.source)
	}

	if hasMisusedTimestamps(s) {
		return errTimestamps
	}

	if hasMisusedSpeakers(s) {
		return errSpeakers
	}

	if err := validateTranslation(s); err != nil {
		return err
	}

	if s.jobs < minJobs {
		return fmt.Errorf(errJobsTemplate, minJobs, maxJobs)
	}

	if s.jobs > maxJobs {
		return fmt.Errorf(errJobsTemplate, minJobs, maxJobs)
	}

	return nil
}

func validateInputs(s *settings, ins []inputs.Input) error {
	if s.source != sourceCaptions {
		return nil
	}

	for _, in := range ins {
		if !slices.Contains([]string{"youtube", "x", "tiktok", "bluesky", "dailymotion", "linkedin"}, in.Platform) {
			return fmt.Errorf(errCaptionsTemplate, in.Raw)
		}
	}

	return nil
}

func validateTranslation(s *settings) error {
	if s.translate == "" {
		if s.translation != "" {
			return errTranslationAlone
		}

		return nil
	}

	if !translateCode.MatchString(s.translate) {
		return fmt.Errorf(errTranslateTemplate, s.translate)
	}

	if s.translation != "" && s.translation != "both" && s.translation != "only" {
		return fmt.Errorf(errTranslationTemplate, s.translation)
	}

	return nil
}
