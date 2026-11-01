package files

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/transcript1-com/cli/internal/inputs"
)

func Existing(dir string, in inputs.Input, format string, fullName bool) (string, bool) {
	return ExistingTranslated(dir, in, format, fullName, Translation{})
}

func ExistingTranslated(dir string, in inputs.Input, format string, fullName bool, tr Translation) (string, bool) {
	if in.Kind == inputs.Link {
		if in.VideoID == "" {
			return "", false
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}

	ext := Ext(format)
	exact := baseName(in, "", fullName)
	suffix := " [" + Sanitize(in.VideoID) + "]"
	for _, e := range entries {
		if e.IsDir() {
			continue
		}

		name := e.Name()
		stem, ok := strings.CutSuffix(name, ext)
		if !ok {
			continue
		}

		if tr.Lang != "" {
			cut := strings.LastIndex(stem, ".")
			if cut < 0 || !tr.matches(stem[cut+1:]) {
				continue
			}

			stem = stem[:cut]
		}

		match := stem == exact
		if in.Kind == inputs.Link {
			match = strings.HasSuffix(stem, suffix)
		}

		if match {
			return filepath.Join(dir, name), true
		}
	}

	return "", false
}
